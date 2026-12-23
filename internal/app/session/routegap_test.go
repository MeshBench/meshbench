package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Asking for a route where there is none searched for new masts for as long as
// that took and then said "no route", never where the way broke.
func TestTheBreakInARouteIsNamed(t *testing.T) {
	w := &state.World{
		Nodes: []state.Node{{Name: "a", Lat: 56}, {Name: "b", Lat: 56.1, Kind: "simple-repeater"}, {Name: "c", Lat: 56.3, Kind: "simple-repeater"}, {Name: "d", Lat: 56.4}},
		Links: []state.Link{
			{A: 0, B: 1, Known: true, MarginDB: 10}, {A: 2, B: 3, Known: true, MarginDB: 5},
			{A: 1, B: 2, Known: true, MarginDB: -3},
		},
	}
	if g := gapBetween(w, "a", "b"); g != nil {
		t.Errorf("a gap between two nodes that hear each other: %+v", g)
	}
	g := gapBetween(w, "a", "d")
	if g == nil || g.A != "b" || g.B != "c" || g.Km < 22 || g.Km > 23 {
		t.Errorf("the break is b to c, 22 km; got %+v", g)
	}
	w.Nodes[1].Kind = "companion"
	w.Links[2].MarginDB = 3
	if g := gapBetween(w, "a", "d"); g == nil {
		t.Error("a companion was taken for a relay")
	}
	w.Links = nil
	if g := gapBetween(w, "a", "d"); g != nil {
		t.Errorf("a gap claimed before anything was measured: %+v", g)
	}
}
