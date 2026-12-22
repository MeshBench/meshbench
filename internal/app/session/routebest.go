package session

import (
	"fmt"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/geo"
	"github.com/MeshBench/meshbench/internal/study/planning"
)

// plannedRoute is one found route as the world holds it: every point along it,
// and each new mast with where it stands and the node nearest to it, because
// "new mast" on its own is nowhere anybody could go.
func plannedRoute(r planning.Route, existing []planning.Site) state.Route {
	out := state.Route{NewSites: r.NewSites, Hops: len(r.Sites) - 1, LongestHopKm: r.LongestHopKm}
	for i, site := range r.Sites {
		name := site.Name
		if !site.Existing {
			name = "new mast"
			if r.NewSites > 1 {
				name = fmt.Sprintf("new mast %d", len(out.Masts)+1)
			}
			out.Masts = append(out.Masts, newMast(site, existing))
		}
		if i > 0 {
			out.Through += " -> "
		}
		out.Through += name
		out.Path = append(out.Path, [2]float64{site.Lat, site.Lon})
	}
	return out
}

func newMast(site planning.Site, existing []planning.Site) state.Mast {
	m := state.Mast{Lat: site.Lat, Lon: site.Lon, GroundM: site.GroundM, HeightM: site.HeightAGLm}
	for _, n := range existing {
		if km := geo.DistanceKm(site.Lat, site.Lon, n.Lat, n.Lon); m.Near == "" || km < m.NearKm {
			m.Near, m.NearKm = n.Name, km
		}
	}
	return m
}

// orderRoutes puts the one to take first and says why it is first: masts cost
// the most, then every hop is another chance to lose the message, then the
// longest hop is the one most likely to fail.
func orderRoutes(rs []state.Route) {
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := rs[i], rs[j]
		if a.NewSites != b.NewSites {
			return a.NewSites < b.NewSites
		}
		if a.Hops != b.Hops {
			return a.Hops < b.Hops
		}
		return a.LongestHopKm < b.LongestHopKm
	})
	switch {
	case len(rs) == 0:
	case len(rs) == 1:
		rs[0].Why = "the only one found"
	case rs[0].NewSites < rs[1].NewSites && rs[0].NewSites == 0:
		rs[0].Why = "needs nothing built"
	case rs[0].NewSites < rs[1].NewSites:
		rs[0].Why = "fewest new masts"
	case rs[0].Hops < rs[1].Hops:
		rs[0].Why = "fewest hops"
	case rs[0].LongestHopKm < rs[1].LongestHopKm:
		rs[0].Why = "shortest longest hop"
	default:
		rs[0].Why = "level with the next"
	}
}
