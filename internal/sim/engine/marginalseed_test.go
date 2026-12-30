package engine_test

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// A link near the limit decodes on some seeds and misses on others. Without
// that every seed gives the same run, and a sweep's rx_spread is always zero.
func TestSeedsMoveAMarginalCalculatedLink(t *testing.T) {
	half, _ := dsp.DecodeSNRdB(8, 4, 24)

	deliver := func(seed uint64) bool {
		e := linkAt(engine.RFCalculated, 8, 4, half, seed)
		defer func() { _ = e.Close() }()
		frame := make([]byte, 24)
		for i := range frame {
			frame[i] = byte(i)
		}
		_ = e.Run(context.Background(), 10)
		e.InjectFrame(0, frame)
		_ = e.Run(context.Background(), 1500)
		for _, ev := range e.Events() {
			if ev.Kind == "rx" && ev.To == "b" {
				return true
			}
		}
		return false
	}

	got := 0
	const seeds = 16
	for s := uint64(1); s <= seeds; s++ {
		if deliver(s) {
			got++
		}
	}
	// Neither always nor never: the seed moves the run.
	if got == 0 || got == seeds {
		t.Fatalf("a marginal link delivered on %d of %d seeds; the seed does not move "+
			"the run, so rx_spread is still structurally zero", got, seeds)
	}

	// And still deterministic: the same seed gives the same answer every time.
	first := deliver(7)
	for i := 0; i < 3; i++ {
		if deliver(7) != first {
			t.Fatal("one seed gave two answers; the run is no longer reproducible")
		}
	}
}
