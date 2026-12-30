package engine_test

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// A receiver has one demodulator, however long the traffic has gone on. These
// layouts are ones where it was let decode two packets at once.
func TestNoReceiverDecodesTwoPacketsAtOnce(t *testing.T) {
	const preambleMs = 131
	for _, seed := range []uint64{45, 687, 922, 1096, 1170, 1941} {
		r := rand.New(rand.NewPCG(seed, 7))
		e := engine.New(flat{100}, engine.Config{StepMs: 5, Seed: seed, RFMode: engine.RFWaveform})
		spread := []float64{0.5, 0.1, 1.2}[seed%3]
		for i := range 20 {
			n := node(string(rune('A'+i)), 56.5+spread*r.Float64(), -4+2*spread*r.Float64(), 14)
			n.Radio.CentreHz, n.Radio.BandwidthHz = 869.618e6, 62500
			n.Radio.SpreadFactor, n.Radio.CodingRate = 8, 4
			e.Add(n, nil)
		}
		started, at := map[string]uint32{}, uint32(10)
		for sender := range 6 {
			_ = e.Run(context.Background(), at)
			frame := make([]byte, 40)
			for i := range frame {
				frame[i] = byte(i*(11+2*sender) + sender*31 + int(seed))
			}
			e.InjectFrame(sender, frame)
			started[string(rune('A'+sender))] = at
			at += uint32(5 * r.IntN(50))
		}
		_ = e.Run(context.Background(), at+3000)
		until := map[string]uint32{}
		heard := 0
		for _, ev := range e.Events() {
			if ev.Kind != "rx" {
				continue
			}
			heard++
			if from := started[ev.From]; from+preambleMs < until[ev.To] {
				t.Errorf("seed %d: %s had another packet until %d ms and decoded %s from %d ms",
					seed, ev.To, until[ev.To], ev.From, from)
			}
			until[ev.To] = max(until[ev.To], ev.AtMs)
		}
		if heard == 0 {
			t.Errorf("seed %d: nothing was heard at all", seed)
		}
		_ = e.Close()
	}
}
