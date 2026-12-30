package scenario

import (
	"math"
	"slices"

	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/world/provider"
)

// fewestNoiseFloors is how many nodes have to say how loud it is where they
// stand before the others are taken to be like them.
const fewestNoiseFloors = 5

// siteNoiseDB is how much louder than the receiver's own noise a record says
// it is there, and whether it says.
func siteNoiseDB(r provider.NodeRecord, noiseFigDB float64) (float64, bool) {
	if r.NoiseFloorDBm >= 0 || r.NoiseBandwidthHz <= 0 {
		return 0, false
	}
	return math.Max(0, math.Round(r.NoiseFloorDBm-dsp.NoiseFloorDBm(r.NoiseBandwidthHz, noiseFigDB))), true
}

// setSiteNoise gives each node the noise its record reports, and the rest the
// middle one of those: a place with no noise of its own is rare, and taking
// every silent node for one makes the network better than it is.
func setSiteNoise(r *ImportResult, records map[string]provider.NodeRecord) {
	var said []float64
	for i := range r.Nodes {
		n := &r.Nodes[i].Node
		if db, ok := siteNoiseDB(records[n.Name], n.NoiseFigureDB); ok {
			n.SiteNoiseDB = db
			said = append(said, db)
		}
	}
	r.NoiseReported = len(said)
	if len(said) < fewestNoiseFloors {
		return
	}
	slices.Sort(said)
	r.TypicalNoiseDB = said[len(said)/2]
	for i := range r.Nodes {
		n := &r.Nodes[i].Node
		if _, ok := siteNoiseDB(records[n.Name], n.NoiseFigureDB); !ok {
			n.SiteNoiseDB = r.TypicalNoiseDB
		}
	}
}
