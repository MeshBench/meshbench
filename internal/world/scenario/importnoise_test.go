package scenario_test

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/world/provider"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func TestAnImportBringsTheNoiseOfItsSites(t *testing.T) {
	node := func(name string, floor float64) provider.NodeRecord {
		r := provider.NodeRecord{Name: name, HasPosition: true, Lat: 56, Lon: -3, Kind: "repeater"}
		if floor != 0 {
			r.NoiseFloorDBm, r.NoiseBandwidthHz = floor, 62_500
		}
		return r
	}
	noise := func(records ...provider.NodeRecord) map[string]float64 {
		t.Helper()
		res, err := scenario.Import(records, scenario.ImportOptions{DefaultBoard: "RAK_4631", Radio: scenario.DefaultRadio()})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]float64{}
		for _, n := range res.Nodes {
			out[n.Node.Name] = n.Node.SiteNoiseDB
		}
		return out
	}
	got := noise(node("quiet", -121), node("a", -115), node("b", -110), node("c", -100), node("mast", -80), node("silent", 0))
	for name, want := range map[string]float64{"quiet": 0, "a": 5, "b": 10, "c": 20, "mast": 40, "silent": 10} {
		if got[name] != want {
			t.Errorf("%s: %v dB over a quiet place, want %v", name, got[name], want)
		}
	}
	if few := noise(node("mast", -80), node("silent", 0)); few["mast"] != 40 || few["silent"] != 0 {
		t.Errorf("one report was taken for all of them: %v", few)
	}
}
