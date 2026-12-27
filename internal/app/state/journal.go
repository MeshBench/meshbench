package state

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// The journal: every command the store has been driven with, so a session
// picked up cold can be asked how it got here.
//
// Two states that look identical in a snapshot can have very different
// histories - a mesh warmed from a fixture and one built node by node read the
// same - and nothing else records the difference. The scenario lives in the
// process and a restart loses it, so the journal is also the only thing that
// says a restart happened.
//
// Written where every verb already funnels through, on the store's own
// goroutine, so a click and a script are recorded on the same path. What is
// left out is the point of it: a journal that records every poll and every
// worker's progress report is noise, not a history. See ExcludeFromJournal.

// journalCap bounds the ring. A driven session is a few hundred real commands;
// past that the oldest fall off, because the recent history is the useful one
// and an unbounded log of a long run is the thing this is trying not to be.
const journalCap = 512

// JournalEntry is one command, as it was given. AtMs is wall-clock unix
// milliseconds so a reader can tell "nothing before this" from "nothing yet".
// Nodes is the node count when it ran, so the history shows the scenario
// growing; Err is set when the command failed, because a refused command is
// part of how a session got here too. Arg is a compact rendering of the
// argument - which file was opened, which seed was set - not the whole of it,
// which for some verbs is a binary frame.
//
// The first entry of every session is session.start, so a restart is visible
// rather than inferred: a journal that begins mid-sequence is one whose process
// was rebuilt under it.
type JournalEntry struct {
	Seq   uint64 `json:"seq"`
	AtMs  int64  `json:"at_ms"`
	Verb  string `json:"verb"`
	Nodes int    `json:"nodes"`
	// NowMs and Playing are the run's own clock as the command arrived, and
	// whether it was moving: a message sent three seconds into a run is only
	// sent again if it goes three seconds into the next one.
	NowMs   uint32 `json:"now_ms"`
	Playing bool   `json:"playing,omitempty"`
	Err     string `json:"err,omitempty"`
	Arg     string `json:"arg,omitempty"`
	// Params is whether the command carried any parameters at all. Arg cannot
	// say: a bare number or a list has no short form and is recorded as "",
	// which read as no parameters, so a change made that way did not count.
	Params bool `json:"params,omitempty"`
	// Call is the parameters whole, as a script would send them, so a history
	// can be run again: Arg is for reading and cannot be. Empty where there
	// were none, or where they were too big to keep.
	Call json.RawMessage `json:"call,omitempty"`
}

// journalCallMax is the most of one command's parameters kept whole. The ring
// holds a few hundred, so this bounds it to a couple of megabytes.
const journalCallMax = 4096

func journalCall(params any) json.RawMessage {
	if !hasParams(params) {
		return nil
	}
	raw, err := json.Marshal(params)
	if err != nil || len(raw) > journalCallMax {
		return nil
	}
	return raw
}

// ExcludeFromJournal names the verbs the journal must not record. It is called
// once at start-up, before the store runs, so it needs no lock.
//
// Two kinds are left out. The worker callbacks - a background goroutine calling
// back through the store to publish a coverage raster or report a firmware
// process is up - are the process talking to itself, not a command anyone gave.
// The polls - listing nodes, reading a console, asking the current state - a
// script fires in a loop to wait for something, and a hundred of them say
// nothing about what changed. What is left is the history.
func (s *Store) ExcludeFromJournal(verbs ...string) {
	if s.journalSkip == nil {
		s.journalSkip = make(map[string]bool, len(verbs))
	}
	for _, v := range verbs {
		s.journalSkip[v] = true
	}
}

// SkipsJournal reports whether a verb is one of the excluded. Asked by the test
// that holds the exclusions against the registrations: the exclusions are set
// once at start-up and nothing later can tell they were.
func (s *Store) SkipsJournal(verb string) bool { return s.journalSkip[verb] }

// ExcludeReadsFromJournal names the verbs that read when called with nothing
// but which node, and change something when called with more: sim.kind
// answers which kind a run is, and sim.kind {real: false} makes it a
// channel-only one; node.radio {node} reads a node's radio. Only a change is
// history. The settings screen reads a dozen of these each time
// it opens, and the History page was filling with them.
func (s *Store) ExcludeReadsFromJournal(verbs ...string) {
	if s.journalReads == nil {
		s.journalReads = make(map[string]bool, len(verbs))
	}
	for _, v := range verbs {
		s.journalReads[v] = true
	}
}

// journalRecord appends one command, unless it is excluded - errors included,
// because a refused command is history too. Called on the store's goroutine,
// from the same place a verb is dispatched.
//
// at carries the run's clock from before the command, which may have moved it.
func (s *Store) journalRecord(at JournalEntry, verb string, params any, err error) {
	if s.journalSkip[verb] {
		return
	}
	if s.journalReads[verb] && onlyAsks(params) {
		return
	}
	arg := journalArg(params)
	e := JournalEntry{
		Seq: s.seq, AtMs: time.Now().UnixMilli(), Verb: verb,
		NowMs: at.NowMs, Playing: at.Playing,
		Nodes: len(s.world.Nodes), Arg: arg, Params: hasParams(params),
		Call: journalCall(params),
	}
	if err != nil {
		e.Err = err.Error()
	}
	s.appendJournal(e)
}

func (s *Store) appendJournal(e JournalEntry) {
	if len(s.journal) >= journalCap {
		copy(s.journal, s.journal[1:])
		s.journal = s.journal[:journalCap-1]
	}
	s.journal = append(s.journal, e)
}

// Journal is the started-at time and the commands since, newest last, copied so
// the caller may hold it while the store keeps recording. Read from a verb
// handler, which runs on the store's goroutine, so it takes no lock.
func (s *Store) Journal() (startedMs int64, entries []JournalEntry) {
	out := make([]JournalEntry, len(s.journal))
	copy(out, s.journal)
	return s.journalStart.UnixMilli(), out
}

// onlyAsks is whether params say nothing beyond which node they are about. A
// bare string is not taken as asking: for some verbs it is the value being set.
func onlyAsks(params any) bool {
	switch p := params.(type) {
	case nil:
		return true
	case map[string]any:
		for k := range p {
			if k != "node" {
				return false
			}
		}
		return true
	case map[string]string:
		for k := range p {
			if k != "node" {
				return false
			}
		}
		return true
	}
	return false
}

// journalArg renders an argument small enough to keep: a bare string as itself,
// a parameter map as its sorted key=value pairs, and anything else - a matrix,
// a frame - as nothing, because its shape is not what a history is for. Bounded
// so one oversized argument cannot blow the ring's memory.
func journalArg(params any) string {
	const max = 120
	clip := func(s string) string {
		s = strings.TrimSpace(s)
		if len(s) > max {
			return s[:max-1] + "…"
		}
		return s
	}
	switch p := params.(type) {
	case nil:
		return ""
	case string:
		return clip(p)
	case map[string]any:
		keys := make([]string, 0, len(p))
		for k := range p {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			switch v := p[k].(type) {
			case string, float64, int, bool:
				parts = append(parts, fmt.Sprintf("%s=%v", k, v))
			default:
				parts = append(parts, k)
			}
		}
		return clip(strings.Join(parts, " "))
	default:
		return ""
	}
}

// hasParams is whether a command carried anything: nil and an empty map are
// the two spellings of nothing.
func hasParams(params any) bool {
	switch p := params.(type) {
	case nil:
		return false
	case map[string]any:
		return len(p) > 0
	case string:
		return p != ""
	default:
		return true
	}
}
