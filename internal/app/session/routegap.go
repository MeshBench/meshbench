package session

import (
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/geo"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// gapBetween is where the way from one node to another breaks today: nil when
// links that close already join them, and otherwise the two nodes nearest each
// other across the break. A search for new masts takes a while over real
// ground, and this is known before it starts.
func gapBetween(w *state.World, from, to string) *state.RouteGap {
	at := map[string]int{}
	for i := range w.Nodes {
		at[w.Nodes[i].Name] = i
	}
	next := make([][]int, len(w.Nodes))
	measured := false
	for _, l := range w.Links {
		measured = measured || l.Known
		if l.MarginDB > 0 {
			next[l.A], next[l.B] = append(next[l.A], l.B), append(next[l.B], l.A)
		}
	}
	if !measured {
		return nil
	}
	near := reaches(w, next, at[from])
	if near[at[to]] {
		return nil
	}
	far := reaches(w, next, at[to])
	var out *state.RouteGap
	for a := range near {
		for b := range far {
			na, nb := w.Nodes[a], w.Nodes[b]
			km := geo.DistanceKm(na.Lat, na.Lon, nb.Lat, nb.Lon)
			if out == nil || km < out.Km {
				out = &state.RouteGap{A: na.Name, B: nb.Name, Km: km}
			}
		}
	}
	return out
}

// reaches is every node a message starting at i can get to, i included.
func reaches(w *state.World, next [][]int, i int) map[int]bool {
	seen, queue := map[int]bool{i: true}, []int{i}
	for len(queue) > 0 {
		a := queue[0]
		queue = queue[1:]
		if a != i && !relaysForOthers(scenario.Kind(w.Nodes[a].Kind)) {
			continue
		}
		for _, b := range next[a] {
			if !seen[b] {
				seen[b] = true
				queue = append(queue, b)
			}
		}
	}
	return seen
}
