package engine_test

import (
	"context"
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// What a chip reads as the power in its channel is its own noise, the sources
// around it, and whatever is on the air, on its settings or not.
func TestTheChannelLevelIsWhatIsThere(t *testing.T) {
	quiet := -174 + 10*math.Log10(62500) + 6
	level := func(set func(e *engine.Engine)) float64 {
		e := linkAt(engine.RFCalculated, 8, 4, 20, 7919)
		defer func() { _ = e.Close() }()
		if set != nil {
			set(e)
		}
		_ = e.Run(context.Background(), 10)
		return e.ChannelLevelForTest(e.NowMs(), 1)
	}
	if got := level(nil); math.Abs(got-quiet) > 0.1 {
		t.Errorf("a quiet channel reads %.1f dBm, want %.1f", got, quiet)
	}
	during := level(func(e *engine.Engine) {
		_ = e.Run(context.Background(), 5)
		e.InjectFrame(0, make([]byte, 100))
	})
	if math.Abs(during-(quiet+20)) > 0.5 {
		t.Errorf("under a frame 20 dB up it reads %.1f dBm, want %.1f", during, quiet+20)
	}
	mast := level(func(e *engine.Engine) {
		n := node("mast", 56.7, -3.69, 40)
		n.Kind = scenario.Emitter
		n.Radio.CentreHz, n.Radio.BandwidthHz = 869.618e6, 62500
		e.Add(n, nil)
	})
	if mast < quiet+20 {
		t.Errorf("beside a noisy mast it reads %.1f dBm, no higher than a quiet hill", mast)
	}
}
