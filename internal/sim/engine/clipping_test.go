package engine_test

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// halfLostAt is how much louder than a link a rival must be to lose half its
// frames.
func halfLostAt(mode engine.RFMode, r rival, real engine.Realism) float64 {
	lo, hi := 0.0, 30.0
	for hi-lo > 0.5 {
		mid := (lo + hi) / 2
		if heardWith(mode, r, mid, real) > 10 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// A signal loud enough to clip the receiver spoils a weaker one it would
// otherwise let through, and by the same amount in either mode.
func TestClippingCostsTheSameInBothModes(t *testing.T) {
	r := rival{sf: 10, bandwidth: 62500}
	clips := engine.Realism{SaturationDBm: -110}
	wave := halfLostAt(engine.RFWaveform, r, engine.Realism{}) - halfLostAt(engine.RFWaveform, r, clips)
	calc := halfLostAt(engine.RFCalculated, r, engine.Realism{}) - halfLostAt(engine.RFCalculated, r, clips)
	t.Logf("clipping costs %.1f dB in waveform mode and %.1f dB in calculated", wave, calc)
	if wave < 4 {
		t.Fatalf("clipping cost %.1f dB in waveform mode, want it to matter", wave)
	}
	if d := wave - calc; d > 1.5 || d < -1.5 {
		t.Errorf("clipping costs %.1f dB in waveform mode and %.1f dB in calculated", wave, calc)
	}
}

// A receiver with one signal in it hears that signal however hard it clips.
func TestClippingAloneCostsNothing(t *testing.T) {
	clips := engine.Realism{SaturationDBm: -130}
	quiet := rival{sf: 10, bandwidth: 62500}
	for _, mode := range []engine.RFMode{engine.RFWaveform, engine.RFCalculated} {
		if got := heardWith(mode, quiet, -60, clips); got != 20 {
			t.Errorf("%s: %d of 20 arrived, want all", mode, got)
		}
	}
}
