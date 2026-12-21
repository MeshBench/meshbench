package engine

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware/native"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A native node is started on the radio its transmissions are timed by. It
// was started on the run's, so a node on its own settings estimated its
// airtime for one modulation while the engine held the air for another.
func TestNativeNodeStartsOnItsOwnRadio(t *testing.T) {
	e := New(flatEarth{}, Config{StepMs: 10, Seed: 1, SF: 10, BandwidthHz: 250_000, CodingRate: 1})
	own := &scenario.Node{Name: "own"}
	own.Radio.SpreadFactor, own.Radio.BandwidthHz, own.Radio.CodingRate = 8, 62_500, 4
	n := e.nativeBackend(own, "", "", nil, 1).(*native.Native)
	if n.SF != 8 || n.BandwidthKHz != 62.5 || n.CodingRate != 4 {
		t.Fatalf("started on SF%d %.1f kHz CR%d, want the node's SF8 62.5 kHz CR4",
			n.SF, n.BandwidthKHz, n.CodingRate)
	}
	plain := e.nativeBackend(&scenario.Node{Name: "plain"}, "", "", nil, 1).(*native.Native)
	if plain.SF != 10 || plain.BandwidthKHz != 250 || plain.CodingRate != 1 {
		t.Fatalf("a node with no radio of its own started on SF%d %.1f kHz CR%d, want the run's",
			plain.SF, plain.BandwidthKHz, plain.CodingRate)
	}
}
