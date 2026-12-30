package engine_test

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A node beside a noisy mast cannot hear that the channel is taken, in the mode
// that asks the samples and in the one that asks the figures.
func TestLocalNoiseHidesABusyChannel(t *testing.T) {
	for _, mode := range []engine.RFMode{engine.RFWaveform, engine.RFCalculated} {
		busy := func(noisy bool) bool {
			e := linkAt(mode, 8, 4, 0, 7919)
			defer func() { _ = e.Close() }()
			if noisy {
				mast := node("mast", 56.7, -3.69, 40)
				mast.Kind = scenario.Emitter
				mast.Radio.CentreHz, mast.Radio.BandwidthHz = 869.618e6, 62500
				e.Add(mast, nil)
			}
			_ = e.Run(context.Background(), 10)
			e.InjectFrame(0, make([]byte, 100))
			_ = e.Run(context.Background(), 200)
			return e.ChannelBusyForTest(e.NowMs())[1]
		}
		if !busy(false) {
			t.Errorf("%s: a clear frame was not detected", mode)
		}
		if busy(true) {
			t.Errorf("%s: a frame was detected through a mast's noise", mode)
		}
	}
}
