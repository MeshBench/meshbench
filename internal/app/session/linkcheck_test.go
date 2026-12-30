package session

import (
	"encoding/json"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/study/validate"
)

func checkNodes(names ...string) []state.Node {
	out := make([]state.Node, len(names))
	for i, n := range names {
		out[i].Name = n
	}
	return out
}

func TestTheModelIsCheckedOnLinksItGotWrong(t *testing.T) {
	nodes := checkNodes("Hill", "Glen", "Town", "Farm")
	links := []state.Link{
		{A: 0, B: 1, AtoB: 8, BtoA: -4, MarginDB: -4, Known: true},
		{A: 0, B: 2, AtoB: 12, BtoA: 12, MarginDB: 12, Known: true},
	}
	s := &Sim{listened: []validate.Listened{
		{From: "Hill", To: "Glen", Sent: 100, Heard: 90}, // works, and said so
		{From: "Glen", To: "Hill", Sent: 100, Heard: 60}, // works the other way too, and missed
		{From: "Hill", To: "Town", Sent: 100, Heard: 0},  // invented
		{From: "Hill", To: "Farm", Sent: 100, Heard: 0},  // too weak to list, and right
		{From: "Farm", To: "Hill", Sent: 100, Heard: 20}, // marginal
		{From: "Town", To: "Hill", Sent: 5, Heard: 5},    // too few to say
		{From: "Hill", To: "Gone", Sent: 100, Heard: 90}, // not in this network
	}}
	c := s.linkCheckOf(links, nodes)
	if c == nil {
		t.Fatal("no check")
	}
	if c.Works != 2 || c.Right != 1 || c.MissedCount != 1 || c.Never != 2 || c.InventedCount != 1 || c.Marginal != 1 {
		t.Errorf("counted %+v", *c)
	}
	if len(c.Missed) != 1 || c.Missed[0].From != "Glen" || c.Invented[0].To != "Town" {
		t.Errorf("listed %+v and %+v", c.Missed, c.Invented)
	}
	// It goes to the window as JSON, which has no way to say minus infinity.
	if _, err := json.Marshal(c); err != nil {
		t.Error(err)
	}
}

func TestNoCheckBeforeThereIsAnythingToCheck(t *testing.T) {
	if c := (&Sim{}).linkCheckOf([]state.Link{{Known: true}}, checkNodes("a", "b")); c != nil {
		t.Errorf("a check of nothing: %+v", c)
	}
}

func TestEvenLossGetsAsManyWrongEachWay(t *testing.T) {
	var works, never []float64
	for i := range 20 {
		works = append(works, 10+float64(i)) // 10 to 29
		never = append(never, float64(i))    // 0 to 19
	}
	d, ok := evenLoss(works, never)
	if !ok || d < 14 || d > 15 {
		t.Errorf("balanced at %.1f (%v), want between 14 and 15", d, ok)
	}
	if _, ok := evenLoss(works[:3], never); ok {
		t.Error("three links were enough to fit on")
	}
}
