package engine_test

import (
	"context"
	"math"
	"runtime"
	"sync"
	"testing"

	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// linkAt is one sender and one receiver snr decibels apart from the noise.
func linkAt(mode engine.RFMode, sf, cr int, snr float64, seed uint64) *engine.Engine {
	const quiet = -40.0 // any level; the margin it gives sets the real one
	build := func(dBm float64, mode engine.RFMode) *engine.Engine {
		e := engine.New(flat{100}, engine.Config{StepMs: 10, Seed: seed, RFMode: mode})
		for i, name := range []string{"a", "b"} {
			n := node(name, 56.7, -3.9+0.2*float64(i), dBm)
			n.Radio.CentreHz, n.Radio.BandwidthHz = 869.618e6, 62500
			n.Radio.SpreadFactor, n.Radio.CodingRate = sf, cr
			e.Add(n, nil)
		}
		return e
	}
	at := build(quiet, engine.RFCalculated).LinkMargins()[0].MarginDB + dsp.LimitSNRdB(sf)
	return build(quiet+snr-at, mode)
}

func heardShare(t *testing.T, mode engine.RFMode, sf, cr, bytes int, snr float64, runs int) float64 {
	t.Helper()
	var mu sync.Mutex
	var wg sync.WaitGroup
	heard := 0
	slots := make(chan struct{}, runtime.NumCPU())
	for i := range runs {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			e := linkAt(mode, sf, cr, snr, uint64(i+1)*7919)
			frame := make([]byte, bytes)
			for k := range frame {
				frame[k] = byte(37 + k*11 + i*3)
			}
			_ = e.Run(context.Background(), 10)
			e.InjectFrame(0, frame)
			_ = e.Run(context.Background(), 20000)
			for _, ev := range e.Events() {
				if ev.To == "b" && ev.Kind == "rx" {
					mu.Lock()
					heard++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	return float64(heard) / float64(runs)
}

// The two modes are asked the same question and must give the same answer.
func TestBothModesLoseTheSameFrames(t *testing.T) {
	runs := 150
	if testing.Short() {
		runs = 60
	}
	for _, c := range []struct{ sf, cr, bytes int }{
		{8, 4, 80}, {8, 1, 80}, {7, 4, 80}, {7, 1, 180}, {9, 1, 20},
		{10, 4, 40}, {11, 1, 64}, {12, 1, 64}, {12, 4, 40},
		{5, 1, 64}, {5, 4, 150}, {6, 1, 64}, {6, 4, 40},
	} {
		for _, below := range []float64{0.5, 1.5, 2.5, 3.5} {
			snr := dsp.LimitSNRdB(c.sf) - below
			iq := heardShare(t, engine.RFWaveform, c.sf, c.cr, c.bytes, snr, runs)
			calc := heardShare(t, engine.RFCalculated, c.sf, c.cr, c.bytes, snr, runs)
			if math.Abs(iq-calc) > 0.25 {
				t.Errorf("SF%d 4/%d, %d bytes, %.1f dB below the limit: waveform hears %.0f%%, calculated %.0f%%",
					c.sf, c.cr+4, c.bytes, below, 100*iq, 100*calc)
			}
		}
	}
}

// The published limit is where 1% are lost, at every spreading factor. The slow
// ones work far below the noise.
func TestAFrameAtThePublishedLimitArrives(t *testing.T) {
	for sf := 5; sf <= 12; sf++ {
		if got := heardShare(t, engine.RFCalculated, sf, 1, 64, dsp.LimitSNRdB(sf), 400); got < 0.965 {
			t.Errorf("SF%d at its limit: %.1f%% arrived", sf, 100*got)
		}
		if got := heardShare(t, engine.RFCalculated, sf, 1, 64, dsp.LimitSNRdB(sf)-5, 100); got > 0.02 {
			t.Errorf("SF%d 5 dB under its limit: %.1f%% arrived", sf, 100*got)
		}
	}
}
