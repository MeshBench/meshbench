package mapview

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/geo"
)

// registerMapMeasure answers the measure tool from the engine's own sums, so
// the distance on the map is the one a link's length is worked out from.
func registerMapMeasure(st *state.Store) {
	st.Handle("map.measure", func(_ *state.World, p any) (any, error) {
		var v [4]float64
		for i, k := range []string{"from_lat", "from_lon", "to_lat", "to_lon"} {
			x, ok := session.NamedNum(p, k)
			if !ok {
				return nil, fmt.Errorf("map.measure needs from_lat, from_lon, to_lat and to_lon")
			}
			v[i] = x
		}
		return map[string]any{
			"km":          geo.DistanceKm(v[0], v[1], v[2], v[3]),
			"bearing_deg": geo.BearingDeg(v[0], v[1], v[2], v[3]),
		}, nil
	})
}
