package engine_test

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// relayBurst is what a flood does: several nodes of a busy mesh sending within
// a packet's length of each other. It answers which of the others heard whom.
func relayBurst(mode engine.RFMode, seed uint64) map[string]bool {
	r := rand.New(rand.NewPCG(seed, 7))
	e := engine.New(flat{100}, engine.Config{StepMs: 5, Seed: seed, RFMode: mode})
	defer func() { _ = e.Close() }()
	names := make([]string, 30)
	for i := range names {
		names[i] = string(rune('A'+i/10)) + string(rune('0'+i%10))
		n := node(names[i], 56.5+0.5*r.Float64(), -4+0.9*r.Float64(), 14)
		n.Radio.CentreHz, n.Radio.BandwidthHz = 869.618e6, 62500
		n.Radio.SpreadFactor, n.Radio.CodingRate = 8, 4
		e.Add(n, nil)
	}
	at := uint32(10)
	for sender := range 5 {
		_ = e.Run(context.Background(), at)
		frame := make([]byte, 40)
		for i := range frame {
			frame[i] = byte(i*(11+2*sender) + sender*31 + int(seed))
		}
		e.InjectFrame(sender, frame)
		at += uint32(5 * r.IntN(60))
	}
	_ = e.Run(context.Background(), at+3000)
	heard := map[string]bool{}
	for _, ev := range e.Events() {
		if ev.Kind == "rx" {
			heard[ev.From+">"+ev.To] = true
		}
	}
	return heard
}

// Calculated mode has to lose about as much of a busy mesh as waveform mode,
// and mostly the same packets.
func TestABusyMeshIsAsBusyInBothModes(t *testing.T) {
	both, waveform, calculated := 0, 0, 0
	for seed := uint64(1); seed <= 12; seed++ {
		w, c := relayBurst(engine.RFWaveform, seed), relayBurst(engine.RFCalculated, seed)
		waveform, calculated = waveform+len(w), calculated+len(c)
		for k := range w {
			if c[k] {
				both++
			}
		}
	}
	t.Logf("heard: waveform %d, calculated %d, both %d", waveform, calculated, both)
	if ratio := float64(calculated) / float64(waveform); ratio < 0.85 || ratio > 1.1 {
		t.Errorf("calculated mode heard %d packets where waveform heard %d", calculated, waveform)
	}
	if float64(both) < 0.8*float64(waveform) {
		t.Errorf("the modes agree on only %d of %d packets", both, waveform)
	}
}
