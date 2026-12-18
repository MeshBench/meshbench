package session

import (
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// AssertionCheck measures one pass condition against the run so far: whether
// it holds, what was measured and what was wanted, each said as a person
// would read it beside the other.
type AssertionCheck func(w *state.World, a state.Assertion) (ok bool, got, want string)

// AnswerAssertion lets a domain wired in by init measure a kind of pass
// condition the core has no figures for, such as the battery, which only the
// power domain prices. Kept on the session rather than in a package map,
// because two benches open at once are two sessions with two sets of nodes.
func (s *Sim) AnswerAssertion(kind string, f AssertionCheck) {
	if s.assertKinds == nil {
		s.assertKinds = map[string]AssertionCheck{}
	}
	s.assertKinds[kind] = f
}

// dutyLimitPct is the ceiling a duty-cycle condition holds a node to when it
// names none: the 10% the Scores panel measures against.
const dutyLimitPct = 10

// checkAssertion measures one claim against the whole run so far. Every
// figure comes from the engine's scoreboard and run-wide counts, never from
// the event table, which keeps only the most recent events and so undercounts
// any run long enough to matter.
func (s *Sim) checkAssertion(w *state.World, a state.Assertion) (ok bool, got, want string) {
	kind := strings.ToLower(a.Kind)
	if f := s.assertKinds[kind]; f != nil {
		return f(w, a)
	}
	switch kind {
	case "delivered", "deliveries", "unique_deliveries":
		n := 0
		for _, sc := range w.Scores {
			if sc.Heard > 0 {
				n++
			}
		}
		return n >= a.AtLeast, fmt.Sprint(n), fmt.Sprintf("at least %d", a.AtLeast)
	case "sent", "transmissions":
		return sentCheck(w, a)
	case "heard":
		return heardCheck(w, a)
	case "duty", "duty_cycle":
		return dutyCheck(w, a)
	case "missed", "lost":
		c := w.Counts
		n := c.HalfDuplex + c.Interference + c.Collision + c.ReceiverBusy + c.Floor + c.Unclassified
		if a.Node != "" {
			return false, "not measured", "missed counts the whole mesh; leave the node out"
		}
		return n <= a.AtMost, fmt.Sprint(n), fmt.Sprintf("at most %d", a.AtMost)
	}
	// An assertion whose kind is not understood must not quietly pass: that
	// is a green run that checked nothing.
	return false, "not measured", "a kind this build understands"
}

// scoreOf is one node's line on the scoreboard.
func scoreOf(w *state.World, name string) (state.Score, bool) {
	for _, sc := range w.Scores {
		if sc.Name == name {
			return sc, true
		}
	}
	return state.Score{}, false
}

func sentCheck(w *state.World, a state.Assertion) (bool, string, string) {
	n := 0
	for _, sc := range w.Scores {
		if a.Node == "" || sc.Name == a.Node {
			n += sc.Sent
		}
	}
	if a.AtMost > 0 {
		return n <= a.AtMost, fmt.Sprint(n), fmt.Sprintf("at most %d", a.AtMost)
	}
	return n >= a.AtLeast, fmt.Sprint(n), fmt.Sprintf("at least %d", a.AtLeast)
}

// heardCheck is one node's receptions, or with no node the fewest any node
// had: "every node hears at least ten" fails on the one that did not.
func heardCheck(w *state.World, a state.Assertion) (bool, string, string) {
	want := fmt.Sprintf("at least %d", a.AtLeast)
	if a.Node != "" {
		sc, ok := scoreOf(w, a.Node)
		if !ok {
			return false, "no node called " + a.Node, want
		}
		return sc.Heard >= a.AtLeast, fmt.Sprint(sc.Heard), want
	}
	if len(w.Scores) == 0 {
		return false, "nothing has run", want
	}
	low := w.Scores[0]
	for _, sc := range w.Scores[1:] {
		if sc.Heard < low.Heard {
			low = sc
		}
	}
	return low.Heard >= a.AtLeast, fmt.Sprintf("%d (%s, the fewest)", low.Heard, low.Name), want
}

// dutyCheck is one node's share of the run on the air, or with no node the
// busiest one's.
func dutyCheck(w *state.World, a state.Assertion) (bool, string, string) {
	limit := a.MaxPct
	if limit <= 0 {
		limit = dutyLimitPct
	}
	want := fmt.Sprintf("at most %.1f%%", limit)
	if a.Node != "" {
		sc, ok := scoreOf(w, a.Node)
		if !ok {
			return false, "no node called " + a.Node, want
		}
		return sc.DutyCyclePct <= limit, fmt.Sprintf("%.2f%%", sc.DutyCyclePct), want
	}
	if len(w.Scores) == 0 {
		return false, "nothing has run", want
	}
	top := w.Scores[0]
	for _, sc := range w.Scores[1:] {
		if sc.DutyCyclePct > top.DutyCyclePct {
			top = sc
		}
	}
	if top.DutyCyclePct == 0 {
		return true, "0% (nothing has sent)", want
	}
	return top.DutyCyclePct <= limit, fmt.Sprintf("%.2f%% (%s, the busiest)", top.DutyCyclePct, top.Name), want
}
