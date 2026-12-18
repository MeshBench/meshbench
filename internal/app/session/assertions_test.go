package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Each pass condition reads the whole run's scoreboard, so it holds or fails
// on the node that decides it, and says which one that was.
func TestPassConditionsReadTheWholeRun(t *testing.T) {
	w := &state.World{
		Scores: []state.Score{
			{Name: "Hub", Sent: 40, Heard: 120, DutyCyclePct: 12.5},
			{Name: "Edge", Sent: 3, Heard: 4, DutyCyclePct: 0.4},
			{Name: "Deaf", Sent: 1},
		},
		Counts: state.EventCounts{Collision: 5, HalfDuplex: 2},
	}
	s := &Sim{}
	for _, c := range []struct {
		a    state.Assertion
		pass bool
		got  string
	}{
		{state.Assertion{Kind: "delivered", AtLeast: 2}, true, "2"},
		{state.Assertion{Kind: "sent", Node: "Hub", AtMost: 30}, false, "40"},
		{state.Assertion{Kind: "heard", AtLeast: 1}, false, "0 (Deaf, the fewest)"},
		{state.Assertion{Kind: "heard", Node: "Edge", AtLeast: 4}, true, "4"},
		{state.Assertion{Kind: "duty"}, false, "12.50% (Hub, the busiest)"},
		{state.Assertion{Kind: "duty", Node: "Edge", MaxPct: 1}, true, "0.40%"},
		{state.Assertion{Kind: "missed", AtMost: 7}, true, "7"},
		{state.Assertion{Kind: "heard", Node: "Nobody"}, false, "no node called Nobody"},
		{state.Assertion{Kind: "battery", AtLeast: 50}, false, "not measured"},
	} {
		ok, got, _ := s.checkAssertion(w, c.a)
		if ok != c.pass || got != c.got {
			t.Errorf("%+v: pass %v got %q, want %v %q", c.a, ok, got, c.pass, c.got)
		}
	}
	// A kind a domain answers is measured by that domain, on this session only.
	s.AnswerAssertion("battery", func(*state.World, state.Assertion) (bool, string, string) { return true, "80.0%", "" })
	if ok, got, _ := s.checkAssertion(w, state.Assertion{Kind: "battery"}); !ok || got != "80.0%" {
		t.Fatalf("battery on this session: %v %q", ok, got)
	}
	if _, got, _ := (&Sim{}).checkAssertion(w, state.Assertion{Kind: "battery"}); got != "not measured" {
		t.Fatalf("battery on another session: %q", got)
	}
}
