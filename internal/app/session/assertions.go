package session

import (
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/sim/engine"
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

// checkAssertion measures one claim against the whole run so far. Every
// figure comes from the engine's scoreboard and run-wide counts, never from
// the event table, which keeps only the most recent events and so undercounts
// any run long enough to matter. What passes is the engine's to decide, so a
// network judged here is judged the same by the test command.
func (s *Sim) checkAssertion(w *state.World, a state.Assertion) (ok bool, got, want string) {
	kind := strings.ToLower(a.Kind)
	if f := s.assertKinds[kind]; f != nil {
		return f(w, a)
	}
	claim := engine.Assertion{Kind: engine.AssertKind(kind), Node: a.Node, WithinMs: a.WithinMs,
		AtLeast: a.AtLeast, AtMost: a.AtMost, MaxPct: a.MaxPct}
	if claim.Kind == engine.AssertReceives && s.eng != nil {
		r := s.eng.Check([]engine.Assertion{claim})[0]
		return r.Passed, r.Detail, fmt.Sprintf("within %.1f s", float64(a.WithinMs)/1000)
	}
	board := make([]engine.Score, len(w.Scores))
	for i, sc := range w.Scores {
		board[i] = engine.Score(sc)
	}
	c := w.Counts
	lost := c.HalfDuplex + c.Interference + c.Collision + c.ReceiverBusy + c.Floor + c.Unclassified
	if ok, got, want, known := engine.Judge(claim, board, lost); known {
		return ok, got, want
	}
	// An assertion whose kind is not understood must not quietly pass: that
	// is a green run that checked nothing.
	return false, "not measured", "a kind this build understands"
}
