package boundary

import (
	"math"
	"strconv"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// aroundKm is how far the box round a hill or a village reaches each way: the
// ground a first few nodes would stand on.
const aroundKm = 6.0

// around is the country round a place that has a point and no outline: a hill,
// or a village nobody has drawn the edge of. Anything else with a point is a
// bus stop or a shop, and is refused.
func around(name, display, category, kind, lat, lon string) (Found, bool) {
	hill := category == "natural" && (kind == "peak" || kind == "hill" || kind == "ridge" || kind == "volcano" || kind == "saddle")
	if name == "" || (!hill && category != "place") {
		return Found{}, false
	}
	la, e1 := strconv.ParseFloat(lat, 64)
	lo, e2 := strconv.ParseFloat(lon, 64)
	if e1 != nil || e2 != nil || math.Abs(la) > 85 {
		return Found{}, false
	}
	dLat := aroundKm / 111.32
	dLon := dLat / math.Cos(la*math.Pi/180)
	at := func(y, x float64) scenario.LatLon {
		return scenario.LatLon{Lat: la + y*dLat, Lon: lo + x*dLon}
	}
	ring := scenario.Ring{at(-1, -1), at(-1, 1), at(1, 1), at(1, -1), at(-1, -1)}
	return Found{Name: name, DisplayName: display, Kind: kind, Lat: la, Lon: lo,
		Boundaries: []scenario.Boundary{{Name: name, Source: "osm", Rings: []scenario.Ring{ring}}}}, true
}
