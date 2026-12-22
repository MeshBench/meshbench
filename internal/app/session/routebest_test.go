package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/study/planning"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Suggestions came back as "new mast" with no place, and nothing said which to
// take or why.
func TestARouteSaysWhereItsMastsGoAndWhyItIsFirst(t *testing.T) {
	a := planning.Site{Lat: 56, Lon: -3, Existing: true, Name: "A"}
	b := planning.Site{Lat: 56.4, Lon: -3, Existing: true, Name: "B"}
	r := plannedRoute(planning.Route{NewSites: 2, Sites: []planning.Site{a,
		{Name: "proposed-4", Lat: 56.1, Lon: -3, GroundM: 300, HeightAGLm: 15}, {Lat: 56.3, Lon: -3}, b}}, []planning.Site{a, b})
	if r.Through != "A -> new mast 1 -> new mast 2 -> B" || len(r.Path) != 4 {
		t.Errorf("got %q over %v", r.Through, r.Path)
	}
	if len(r.Masts) != 2 || r.Masts[0].Near != "A" || r.Masts[1].Near != "B" || r.Masts[0].GroundM != 300 || r.Masts[0].HeightM != 15 {
		t.Errorf("the masts are %+v", r.Masts)
	}
	for _, c := range []struct {
		first, second state.Route
		why           string
	}{
		{state.Route{Hops: 4}, state.Route{NewSites: 1, Hops: 2}, "needs nothing built"},
		{state.Route{NewSites: 1, Hops: 4}, state.Route{NewSites: 2, Hops: 2}, "fewest new masts"},
		{state.Route{NewSites: 1, Hops: 2, LongestHopKm: 9}, state.Route{NewSites: 1, Hops: 3}, "fewest hops"},
		{state.Route{Hops: 2, LongestHopKm: 5}, state.Route{Hops: 2, LongestHopKm: 6}, "shortest longest hop"},
	} {
		rs := []state.Route{c.second, c.first}
		orderRoutes(rs)
		if rs[0].Why != c.why || rs[1].Why != "" || rs[0].Hops != c.first.Hops {
			t.Errorf("want %q first, got %+v", c.why, rs)
		}
	}
}

// The search priced every pair as the first node in the list, so it planned a
// route over nodes the map showed no link between.
func TestARouteOverNodesHereUsesTheLinksTheMapDraws(t *testing.T) {
	s := &Sim{nodes: []scenario.Node{{Name: "a", Kind: scenario.Companion}, {Name: "b", Kind: scenario.SimpleRepeater}, {Name: "c", Kind: scenario.Companion}}}
	site := func(n string) planning.Site { return planning.Site{Name: n, Existing: true} }
	c := s.newRouteChecker([]state.Link{{A: 0, B: 1, Known: true, MarginDB: 4}, {A: 1, B: 2, Known: true, MarginDB: -4}})
	if !c.Works(site("b"), site("a")) || c.Works(site("b"), site("c")) || c.Works(site("a"), site("c")) {
		t.Error("a route disagrees with the links that were measured")
	}
}
