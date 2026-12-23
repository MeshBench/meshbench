// The map's view into the loaded environment.
//
// A read-side bridge, not a verb: footprints are drawn per viewport per
// frame-ish, and the world snapshot is the wrong vehicle for a city of
// polygons. The tile store locks itself, so concurrent reads from the frame
// loop are safe.
package session

import (
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/environ"
	"github.com/MeshBench/meshbench/internal/rf/geo"
	"github.com/MeshBench/meshbench/internal/rf/propagation"
)

// Environment is the buildings paths are priced through, or nil for bare earth.
func (s *Sim) Environment() environ.Provider {
	if s.eng != nil && s.eng.Env != nil {
		return s.eng.Env
	}
	if s.envDir == "" {
		return nil
	}
	if s.envView == nil {
		s.envView = environ.OpenTiles(s.envDir)
	}
	return s.envView
}

// BuildingLoss prices the buildings on a path between two places, given as
// latitude, longitude and height above ground, over the ground it is handed:
// what the engine charges a pair of nodes, for places that are not nodes. Safe
// on a worker, since what it reads is taken now.
func (s *Sim) BuildingLoss(ground propagation.Terrain, freqMHz float64) func(a, b [3]float64) float64 {
	env := s.Environment()
	return func(a, b [3]float64) float64 {
		if env == nil {
			return 0
		}
		ga, okA := ground.ElevationM(a[0], a[1])
		gb, okB := ground.ElevationM(b[0], b[1])
		if !okA || !okB {
			return 0
		}
		return environ.PathBuildingLossDB(env, ground, a[0], a[1], ga+a[2], b[0], b[1], gb+b[2],
			geo.DistanceKm(a[0], a[1], b[0], b[1])*1000, freqMHz)
	}
}

// BuildingsIn is the map's buildings provider: everything standing inside
// the box, as drawable rings, or nil when no environment is loaded.
func (s *Sim) BuildingsIn(south, west, north, east float64) []state.BuildingPoly {
	env := s.Environment()
	if env == nil {
		return nil
	}
	bs := env.Buildings(south, west, north, east)
	out := make([]state.BuildingPoly, 0, len(bs))
	for _, b := range bs {
		out = append(out, state.BuildingPoly{Ring: b.Footprint, Material: b.Material})
	}
	return out
}
