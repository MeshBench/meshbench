package engine_test

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// Every check the window can make has to be one the test command understands,
// or a network saved from one fails in the other for no reason of its own.
func TestEveryCheckTheWindowMakesIsJudged(t *testing.T) {
	board := []engine.Score{
		{Name: "Hub", Sent: 40, Heard: 120, DutyCyclePct: 12.5, UniqueDelivery: 300},
		{Name: "Edge", Sent: 3, Heard: 4, DutyCyclePct: 0.4},
		{Name: "Deaf", Sent: 1},
	}
	for _, c := range []struct {
		a    engine.Assertion
		pass bool
		got  string
	}{
		// Nodes that heard something, not the three hundred deliveries.
		{engine.Assertion{Kind: "delivered", AtLeast: 3}, false, "2"},
		{engine.Assertion{Kind: "heard", Node: "Edge", AtLeast: 4}, true, "4"},
		{engine.Assertion{Kind: "heard", AtLeast: 1}, false, "0 (Deaf, the fewest)"},
		{engine.Assertion{Kind: "heard", Node: "Nobody"}, false, "no node called Nobody"},
		{engine.Assertion{Kind: "sent", Node: "Hub", AtMost: 30}, false, "40"},
		{engine.Assertion{Kind: "sent", Node: "Nobody", AtMost: 30}, false, "no node called Nobody"},
		{engine.Assertion{Kind: "relays-at-most", Node: "Deaf"}, false, "1"},
		{engine.Assertion{Kind: "duty"}, false, "12.50% (Hub, the busiest)"},
		{engine.Assertion{Kind: "duty-below", MaxPct: 15}, true, "12.50% (Hub, the busiest)"},
		{engine.Assertion{Kind: "missed", AtMost: 7}, true, "7"},
	} {
		ok, got, _, known := engine.Judge(c.a, board, 7)
		if !known || ok != c.pass || got != c.got {
			t.Errorf("%+v: known %v pass %v got %q, want %v %q", c.a, known, ok, got, c.pass, c.got)
		}
		if said := c.a.String(); said == string(c.a.Kind) {
			t.Errorf("%s has no words of its own", c.a.Kind)
		}
	}
}

// A check nothing here can measure says so, and does not pass.
func TestACheckNobodyUnderstandsFails(t *testing.T) {
	e := engine.New(flat{100}, engine.Config{StepMs: 10, FreqMHz: 869.525,
		BandwidthHz: 250e3, SF: 10, CodingRate: 1, NoiseFigDB: 6})
	for kind, want := range map[engine.AssertKind]string{"battery": "not measured here", "vibes": `"vibes" is not a check`} {
		r := e.Check([]engine.Assertion{{Kind: kind}})[0]
		if r.Passed || !strings.Contains(r.Detail, want) {
			t.Errorf("%s: passed %v, %q", kind, r.Passed, r.Detail)
		}
	}
}
