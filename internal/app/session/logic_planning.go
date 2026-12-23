package session

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/rf/propagation"
	"github.com/MeshBench/meshbench/internal/study/coverage"
	"github.com/MeshBench/meshbench/internal/study/linkbudget"
	"github.com/MeshBench/meshbench/internal/study/planning"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// routeChecker answers "can these two work" from what the search was started
// on, since it runs on a worker while the network may go on changing.
//
// Two nodes already here work where the map draws a link that closes, so a
// planned route and a drawn link cannot disagree. A mast that is not built yet
// is priced as the repeater nodes.place would put there.
type routeChecker struct {
	nodes    map[string]scenario.Node
	closes   map[[2]string]bool
	measured bool
	ground   propagation.Terrain
	freqMHz  float64
	excessDB float64
	// buildings is what the ones on a path cost it.
	buildings func(a, b [3]float64) float64
	radio     scenario.RadioConfig // what a new mast is set to: what the sender uses
}

func (s *Sim) newRouteChecker(links []state.Link) routeChecker {
	c := routeChecker{nodes: map[string]scenario.Node{}, closes: map[[2]string]bool{},
		ground: s.terrain(), freqMHz: s.freqMHz, excessDB: s.excessLossDB,
		buildings: s.BuildingLoss(s.terrain(), s.freqMHz)}
	for _, n := range s.nodes {
		c.nodes[n.Name] = n
	}
	for _, l := range links {
		c.measured = c.measured || l.Known
		if l.MarginDB > 0 && l.A < len(s.nodes) && l.B < len(s.nodes) {
			a, b := s.nodes[l.A].Name, s.nodes[l.B].Name
			c.closes[[2]string{a, b}], c.closes[[2]string{b, a}] = true, true
		}
	}
	return c
}

func (c routeChecker) Works(a, b planning.Site) bool {
	if c.measured && a.Existing && b.Existing {
		return c.closes[[2]string{a.Name, b.Name}]
	}
	na, nb := c.at(a), c.at(b)
	loss, ok := coverage.LossBetween(c.ground,
		a.Lat, a.Lon, na.HeightAGLm, b.Lat, b.Lon, nb.HeightAGLm, c.freqMHz, 120)
	if !ok {
		return false
	}
	loss += c.excessDB + c.buildings([3]float64{a.Lat, a.Lon, na.HeightAGLm}, [3]float64{b.Lat, b.Lon, nb.HeightAGLm})
	return linkbudget.MarginDB(na, nb, loss) > 0
}

// at is the node standing at a site, or the repeater that would.
func (c routeChecker) at(site planning.Site) scenario.Node {
	if n, ok := c.nodes[site.Name]; ok && site.Existing {
		return n
	}
	n := scenario.Node{Kind: scenario.SimpleRepeater, HeightAGLm: site.HeightAGLm,
		Position:   scenario.LatLon{Lat: site.Lat, Lon: site.Lon},
		TxPowerDBm: placedTxDBm, Antenna: scenario.BoardAntenna(hw.Board{}), Radio: c.radio}
	return n
}

// routesBetween is a search for ways to connect two named nodes, ready to run
// on a worker: everything it reads is taken now.
func (s *Sim) routesBetween(from, to string, links []state.Link) func() ([]state.Route, error) {
	var a, b planning.Site
	existing := make([]planning.Site, 0, len(s.nodes))
	for _, n := range s.nodes {
		site := planning.Site{Lat: n.Position.Lat, Lon: n.Position.Lon,
			HeightAGLm: n.HeightAGLm, Existing: true, Name: n.Name}
		switch {
		case n.Name == from:
			a = site
		case n.Name == to:
			b = site
		case relaysForOthers(n.Kind):
			existing = append(existing, site)
		}
	}
	check, ground := s.newRouteChecker(links), s.terrain()
	check.radio = check.nodes[from].Radio
	return func() ([]state.Route, error) {
		if a.Name == "" || b.Name == "" {
			return nil, fmt.Errorf("need two selected nodes to plan between")
		}
		return searchRoutes(a, b, existing, ground, check)
	}
}

// relaysForOthers is whether a kind passes on what it hears. A companion and a
// room server can end a route and never carry one.
func relaysForOthers(k scenario.Kind) bool {
	return k == scenario.SimpleRepeater || k == scenario.AdvancedRepeater
}

func searchRoutes(a, b planning.Site, existing []planning.Site, ground propagation.Terrain, check routeChecker) ([]state.Route, error) {
	routes, err := planning.Bridge(a, b, ground, check,
		planning.BridgeOptions{
			Existing: existing, MastHeightM: 15, MaxNew: 3,
			CandidateStep: 0.05, Alternatives: 4,
		})
	if err != nil {
		return nil, err
	}
	out := make([]state.Route, 0, len(routes))
	for _, r := range routes {
		out = append(out, plannedRoute(r, append(existing[:len(existing):len(existing)], a, b)))
	}
	orderRoutes(out)
	return out, nil
}
