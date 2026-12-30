package engine_test

import (
	"context"
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// heardAt is the SNR each end hears the other at, over a clear link.
func heardAt(t *testing.T, mode engine.RFMode, r engine.Realism, far string) (there, back float64) {
	t.Helper()
	e := engine.New(flat{100}, engine.Config{StepMs: 10, Seed: 12, RFMode: mode, Realism: r})
	defer func() { _ = e.Close() }()
	for i, name := range []string{"a", far} {
		n := node(name, 56.7, -3.9+0.2*float64(i), -10)
		n.Radio.CentreHz, n.Radio.BandwidthHz = 869.618e6, 62500
		n.Radio.SpreadFactor, n.Radio.CodingRate = 8, 4
		e.Add(n, nil)
	}
	for i := range 2 {
		_ = e.Run(context.Background(), e.NowMs()+10)
		e.InjectFrame(i, []byte{1, 2, 3, 4, byte(i)})
		_ = e.Run(context.Background(), e.NowMs()+3000)
	}
	got := map[string]float64{}
	for _, ev := range e.Events() {
		if ev.To != "" {
			got[ev.From] = ev.SNRdB
		}
	}
	return got["a"], got[far]
}

// One reflection moves a link by the same amount in either mode, and by the
// same amount in either direction.
func TestAnEchoIsTheSamePathBothWaysAndInBothModes(t *testing.T) {
	r := engine.Realism{MultipathEchoDB: 4}
	moved := 0.0
	for _, far := range []string{"b", "c", "d", "e", "f", "g"} {
		plain, _ := heardAt(t, engine.RFCalculated, engine.Realism{}, far)
		wThere, wBack := heardAt(t, engine.RFWaveform, r, far)
		cThere, cBack := heardAt(t, engine.RFCalculated, r, far)
		t.Logf("%s: clear %.1f, waveform %.1f and %.1f, calculated %.1f and %.1f", far, plain, wThere, wBack, cThere, cBack)
		if math.Abs(wThere-wBack) > 0.7 || math.Abs(cThere-cBack) > 0.3 {
			t.Errorf("%s: the two directions fade differently", far)
		}
		if math.Abs(wThere-cThere) > 0.7 {
			t.Errorf("%s: the modes give the echo a different effect", far)
		}
		moved = max(moved, math.Abs(cThere-plain))
	}
	if moved < 2 {
		t.Errorf("no echo moved a link by more than %.1f dB", moved)
	}
}
