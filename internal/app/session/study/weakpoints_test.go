package study

import (
	"slices"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A - Hub - B - C, with a phone at each end, D beside A and B both, a phone
// that hears two repeaters, and a repeater nobody hears.
func TestTheRepeaterEverythingDependsOnIsNamed(t *testing.T) {
	kind := func(name string, k scenario.Kind) scenario.Node { return scenario.Node{Name: name, Kind: k} }
	r, c := scenario.SimpleRepeater, scenario.Companion
	nodes := []scenario.Node{kind("A", r), kind("Hub", r), kind("B", r), kind("C", r),
		kind("Ana", c), kind("Cai", c), kind("Both", c), kind("Lost", r), kind("Ear", scenario.SDRObserver)}
	link := func(a, b int, db float64) state.Link { return state.Link{A: a, B: b, MarginDB: db, Known: true} }
	links := []state.Link{link(0, 1, 9), link(1, 2, 9), link(2, 3, 9), link(0, 4, 9), link(3, 5, 9),
		link(0, 6, 9), link(1, 6, 9), link(0, 2, -4), link(1, 8, 9)}
	m := meshOf(nodes, links)

	weak, spare := m.weakPoints()
	got := map[string][]string{}
	for _, x := range weak {
		got[x.Node] = x.CutOff
	}
	// Losing A costs only its own phone: Both still hears the hub.
	for node, want := range map[string][]string{"A": {"Ana"}, "B": {"C", "Cai"}, "C": {"Cai"}} {
		if !slices.Equal(got[node], want) {
			t.Errorf("without %s, %v are cut off, not %v", node, got[node], want)
		}
	}
	// The phone that hears both sides carries nothing between them.
	if len(got["Hub"]) != 3 || weak[0].Node != "Hub" {
		t.Errorf("the hub cuts off %v and %s comes first", got["Hub"], weak[0].Node)
	}
	if spare != 0 {
		t.Errorf("%d can be lost freely", spare)
	}
	if alone := m.names(m.outside(m.groups(-1), nil)); !slices.Equal(alone, []string{"Lost"}) {
		t.Errorf("%v are on their own already", alone)
	}

	// A second way round the hub, and nothing hangs on it.
	weak, _ = meshOf(nodes, append(links, link(0, 2, 9))).weakPoints()
	if slices.ContainsFunc(weak, func(x weakPoint) bool { return x.Node == "Hub" }) {
		t.Errorf("with a way round it the hub is still weak: %v", weak)
	}
}

// A phone near a repeater that is on its own made that pair the largest part
// left, and the nodes that still had each other were called cut off.
func TestAPhoneBesideALoneRepeaterIsCutOffWithTheRest(t *testing.T) {
	r := scenario.SimpleRepeater
	nodes := []scenario.Node{{Name: "Lone", Kind: r}, {Name: "Hub", Kind: r}, {Name: "A", Kind: r}, {Name: "B", Kind: r}, {Name: "Ana", Kind: scenario.Companion}}
	link := func(a, b int) state.Link { return state.Link{A: a, B: b, MarginDB: 9, Known: true} }
	weak, _ := meshOf(nodes, []state.Link{link(0, 4), link(1, 4), link(1, 2), link(1, 3), link(2, 3)}).weakPoints()
	if len(weak) != 1 || !slices.Equal(weak[0].CutOff, []string{"Ana"}) {
		t.Errorf("without the hub: %+v", weak)
	}
}
