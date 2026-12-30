package engine

import (
	"fmt"
	"maps"
	"strings"
)

// Assertion is a machine-checkable claim about a run.
//
// What turns a scenario into a regression test. Without one, comparing two
// firmware versions means a human reading two event logs and forming an
// opinion; with one, a run passes or fails and a bisect can be automated.
type Assertion struct {
	// Kind is what is being claimed.
	Kind AssertKind
	// Node is who it is about; empty means any node.
	Node string
	// WithinMs bounds a timing claim.
	WithinMs uint32
	// AtLeast and AtMost bound a counting claim.
	AtLeast, AtMost int
	// MaxPct bounds a percentage claim, such as duty cycle.
	MaxPct float64
}

// AssertKind names what a claim measures. The counting kinds are Judge's;
// these are the ones named elsewhere in the tree.
type AssertKind string

const (
	// AssertReceives is "node X receives something within N ms".
	AssertReceives AssertKind = "receives"
	// AssertDutyBelow is "no node exceeded N% duty cycle" — the compliance one,
	// and the one people most want to find out about before a deployment
	// rather than after a letter.
	AssertDutyBelow AssertKind = "duty-below"
)

// Result is one assertion's verdict, with the evidence for it.
type Result struct {
	Assertion Assertion
	Passed    bool
	// Detail is why, in words, and always populated — a failure with no
	// explanation sends someone back to the log this exists to replace.
	Detail string
}

func (a Assertion) String() string {
	who := func(all string) string {
		if a.Node != "" {
			return a.Node
		}
		return all
	}
	switch strings.ToLower(string(a.Kind)) {
	case "receives":
		return fmt.Sprintf("%s receives within %.1f s", nameOrAny(a.Node), float64(a.WithinMs)/1000)
	case "delivered", "deliveries", "unique_deliveries":
		return fmt.Sprintf("at least %d nodes hear something", a.AtLeast)
	case "sent", "transmissions", "relays-at-most":
		if a.AtMost > 0 || a.Kind == "relays-at-most" {
			return fmt.Sprintf("%s sends at most %s", who("every node together"), counted(a.AtMost, "time"))
		}
		return fmt.Sprintf("%s sends at least %s", who("every node together"), counted(a.AtLeast, "time"))
	case "heard":
		return fmt.Sprintf("%s hears at least %s", who("every node"), counted(a.AtLeast, "packet"))
	case "duty", "duty_cycle", "duty-below":
		limit := a.MaxPct
		if limit <= 0 {
			limit = DutyLimitPct
		}
		return fmt.Sprintf("%s is on the air at most %g%% of the run", who("every node"), limit)
	case "missed", "lost":
		return fmt.Sprintf("at most %d receptions are lost", a.AtMost)
	case "battery":
		return fmt.Sprintf("%s keeps at least %d%% charge", who("every node with power set"), a.AtLeast)
	}
	return string(a.Kind)
}

func counted(n int, of string) string {
	if n == 1 {
		return "1 " + of
	}
	return fmt.Sprintf("%d %ss", n, of)
}

// Check evaluates assertions against the run so far.
func (e *Engine) Check(assertions []Assertion) []Result {
	first, board, lost := e.firstReceived(), e.Scoreboard(), e.lost()
	out := make([]Result, 0, len(assertions))
	for _, a := range assertions {
		out = append(out, checkOne(a, first, board, lost))
	}
	return out
}

// lost is every reception this run did not get, whatever took it.
func (e *Engine) lost() int {
	c := e.EventCounts()
	return c[ClassHalfDuplex] + c[ClassInterference] + c[ClassCollision] +
		c[ClassReceiverBusy] + c[ClassFloor] + c[ClassUnclassified]
}

func checkOne(a Assertion, first map[string]uint32, board []Score, lost int) Result {
	if a.Kind == AssertReceives {
		return receives(a, first)
	}
	if ok, got, want, known := Judge(a, board, lost); known {
		return Result{a, ok, got + ", wanted " + want}
	}
	if a.Kind == "battery" {
		return Result{a, false, "the battery is not measured here: check it in the window, or in a headless session"}
	}
	return Result{a, false, fmt.Sprintf("%q is not a check this build understands", a.Kind)}
}

// firstReceived is when each node first received anything. Kept apart from the
// events, which a long run lets go of.
func (e *Engine) firstReceived() map[string]uint32 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return maps.Clone(e.firstRx)
}

func receives(a Assertion, first map[string]uint32) Result {
	who, at, ok := a.Node, uint32(0), false
	if a.Node != "" {
		at, ok = first[a.Node]
	} else {
		for n, ms := range first {
			if !ok || ms < at || ms == at && n < who {
				who, at, ok = n, ms, true
			}
		}
	}
	if ok && at <= a.WithinMs {
		return Result{a, true, fmt.Sprintf("%s received at %.2f s", who, float64(at)/1000)}
	}
	return Result{a, false, fmt.Sprintf("%s received nothing within %.1f s",
		nameOrAny(a.Node), float64(a.WithinMs)/1000)}
}

func nameOrAny(n string) string {
	if n == "" {
		return "any node"
	}
	return n
}

// Divergence is the first moment two runs stopped agreeing.
//
// The number that matters in an A/B: "delivered 1,204 versus 1,331" says
// something changed, and only the first divergence says where to look.
type Divergence struct {
	Found bool
	AtMs  uint32
	Node  string
	// A and B describe what each run did at that instant.
	A, B string
}

// Diverge compares two event ledgers and finds where they first differ.
//
// Compared on what each node did rather than on the raw sequence: two runs may
// interleave events between nodes differently while behaving identically, and a
// diff that flagged that would cry wolf on every comparison.
func Diverge(a, b []Event) Divergence {
	key := func(ev Event) string {
		return fmt.Sprintf("%s|%s|%s|%s", ev.Kind, ev.From, ev.To, shortDetail(ev.Detail))
	}
	for i := 0; i < len(a) && i < len(b); i++ {
		if key(a[i]) == key(b[i]) {
			continue
		}
		return Divergence{
			Found: true, AtMs: a[i].AtMs, Node: laneOf(a[i]),
			A: fmt.Sprintf("%s %s->%s %s", a[i].Kind, a[i].From, a[i].To, a[i].Detail),
			B: fmt.Sprintf("%s %s->%s %s", b[i].Kind, b[i].From, b[i].To, b[i].Detail),
		}
	}
	if len(a) != len(b) {
		longer, at := "A", uint32(0)
		if len(b) > len(a) {
			longer = "B"
			if len(a) < len(b) {
				at = b[len(a)].AtMs
			}
		} else if len(a) > 0 {
			at = a[len(b)].AtMs
		}
		return Divergence{Found: true, AtMs: at,
			A: fmt.Sprintf("%d events", len(a)), B: fmt.Sprintf("%d events", len(b)),
			Node: longer + " kept going"}
	}
	return Divergence{}
}

// shortDetail removes the numbers that legitimately differ run to run — SNR to
// a decimal place, airtime in milliseconds — so a divergence means a different
// *decision*, not a different rounding.
//
// Removed rather than truncated at: the numbers are in the middle of the
// sentence, and cutting at the first one throws away the words after it that
// say what happened.
func shortDetail(d string) string {
	var b strings.Builder
	for _, r := range d {
		if r < '0' || r > '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func laneOf(ev Event) string {
	if ev.Kind == "tx" {
		return ev.From
	}
	return ev.To
}
