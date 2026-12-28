package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/state"
	"time"
)

// ---- act ----

// fieldText is what a form's field says. A field is tidied of the spaces round
// it, except text: those are somebody's words, and on a board's keyboard a
// space is a key like any other.
func fieldText(name, said string) string {
	if name == "text" {
		return said
	}
	return strings.TrimSpace(said)
}

// Do runs a verb on the session. Fields arrive as the form's text and are
// typed here from the verb's own documentation, so the store receives what a
// script on the socket would have sent.
func (b *Bridge) Do(verb string, params map[string]string) Result {
	v := b.byName[verb]
	if v == nil {
		return Result{Said: "no verb called " + verb}
	}
	if v.Internal {
		return Result{Said: verb + " is the session's own callback, not a verb to call"}
	}
	var miss []string
	typed := map[string]any{}
	for _, p := range v.Params {
		raw := fieldText(p.Name, params[p.Name])
		if raw == "" {
			if p.Required {
				miss = append(miss, p.Name)
			}
			continue
		}
		x, err := typeParam(p, raw)
		if err != nil {
			return Result{Said: p.Name + ": " + err.Error()}
		}
		typed[p.Name] = x
	}
	if len(miss) > 0 {
		return Result{Said: "needs " + strings.Join(miss, ", "), Missing: miss}
	}
	// A bare sim.play only moves the clock; the window and headless both
	// bring the mesh up first, and so does this.
	l := b.cur()
	if l == nil && machineWide[verb] && b.spare != nil {
		// With only a Breadboard open, its session does it: what is
		// downloaded or built is the computer's, whoever asked.
		if spare := b.spare(); spare != nil {
			return b.on(spare, verb, typed)
		}
	}
	if l == nil {
		return Result{Said: "nothing is open on this bench"}
	}
	if verb == "sim.play" && len(typed) == 0 {
		if b.starting.Load() {
			return Result{OK: true, Said: "Already bringing the mesh up, then playing"}
		}
		ctx, cancel := context.WithCancel(b.ctx)
		b.stopStarting.Store(&cancel)
		b.starting.Store(true)
		go func() {
			defer func() { b.starting.Store(false); cancel() }()
			err := l.sm.PlayWhenReady(ctx, l.st, 0, 0)
			if err != nil && ctx.Err() == nil {
				b.fail("Could not start: " + err.Error())
			}
		}()
		return Result{OK: true, Said: "Bringing the mesh up, then playing"}
	}
	// Pause while it is still coming up calls the play off as well.
	if verb == "sim.pause" && b.starting.Load() {
		if c := b.stopStarting.Load(); c != nil {
			(*c)()
		}
	}
	r := b.call(verb, typed)
	return r
}

// machineWide are the verbs that change this computer rather than a network, so
// any open session can carry them out.
var machineWide = map[string]bool{
	"firmware.download": true, "firmware.source.fetch": true, "firmware.build_ref": true, "firmware.build_result": true,
	"firmware.import": true, "firmware.import_many": true,
	"resource.fetch": true, "resource.install": true, "resource.remove": true,
	"update.download": true, "terrain.allow": true, "job.cancel": true,
	"logs.export": true, "ui.keep_above": true,
}

func (b *Bridge) call(verb string, params any) Result {
	l := b.cur()
	if l == nil {
		return Result{Said: "nothing is open on this bench"}
	}
	return b.on(l, verb, params)
}

// on runs a verb on a given session, which is the bench's own except where
// a setting is read through another's.
func (b *Bridge) on(l *live, verb string, params any) Result {
	p := params
	if m, ok := params.(map[string]any); ok && len(m) == 0 {
		p = nil
	}
	ctx, cancel := context.WithTimeout(b.ctx, 2*time.Minute)
	defer cancel()
	var before uint64
	if snap := l.st.Snapshot(); snap != nil {
		before = snap.Said
	}
	val, err := l.st.Do(ctx, verb, p)
	if err != nil {
		return Result{Said: err.Error(), Code: string(control.CodeOf(err))}
	}
	out := said(val)
	if out == "" {
		out = saidSince(l.st.Snapshot(), before)
	}
	return Result{OK: true, Said: out, Value: val}
}

// saidSince is what the session said into its log after before, newest last:
// the session's own words for a command whose answer has none, such as a save
// that answers only its path and says "saved" and the path in the log. At most
// the last two lines, and nothing when more were said than the log keeps.
func saidSince(snap *state.Snapshot, before uint64) string {
	if snap == nil || snap.Said <= before {
		return ""
	}
	n := int(snap.Said - before)
	if n > len(snap.Log) {
		return ""
	}
	lines := snap.Log[len(snap.Log)-n:]
	if len(lines) > 2 {
		lines = lines[len(lines)-2:]
	}
	return strings.Join(lines, "; ")
}

// said is the toast: what happened, in a line, in the session's own words,
// or nothing. It used to make one up from the verb and its parameters -
// "Done: Layer (map) · name=Buildings on=true" - which says nothing a person
// can use, and reads as an acknowledgement where nothing visible happened.
func said(val any) string {
	if s, ok := val.(string); ok {
		return s
	}
	if m, ok := val.(map[string]any); ok {
		for _, k := range []string{"said", "message", "status"} {
			if s, ok := m[k].(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

func typeParam(p Param, raw string) (any, error) {
	switch p.Type {
	case "number":
		f, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a number", raw)
		}
		return f, nil
	case "bool":
		switch strings.ToLower(raw) {
		case "true", "yes", "on", "1":
			return true, nil
		case "false", "no", "off", "0":
			return false, nil
		}
		return nil, fmt.Errorf("%q is not yes or no", raw)
	case "array":
		if strings.HasPrefix(raw, "[") {
			var a []any
			if err := json.Unmarshal([]byte(raw), &a); err != nil {
				return nil, err
			}
			return a, nil
		}
		var a []any
		for _, x := range strings.Split(raw, ",") {
			if x = strings.TrimSpace(x); x != "" {
				if f, err := strconv.ParseFloat(x, 64); err == nil && !nodeParam("", p.Name) {
					a = append(a, f)
				} else {
					a = append(a, x)
				}
			}
		}
		return a, nil
	case "object":
		// Several object params also take a bare name, a node's for one;
		// only something that looks like JSON is parsed as JSON.
		if !strings.HasPrefix(raw, "{") {
			return raw, nil
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			return nil, fmt.Errorf("needs a JSON object: %w", err)
		}
		return m, nil
	}
	return raw, nil
}

// Playing reports whether the run is advancing.
func (b *Bridge) Playing() bool {
	if s := b.snap(); s != nil {
		return s.Playing
	}
	return false
}

// exampleParams accepts an object of params; some verbs document a bare
// string instead, which carries no per-param example, so it is dropped.
func exampleParams(raw json.RawMessage) map[string]any {
	m := map[string]any{}
	_ = json.Unmarshal(raw, &m)
	return m
}
