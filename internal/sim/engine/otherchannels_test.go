package engine_test

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// rival is another network's transmitter, and how it is tuned against a
// MeshCore link on 869.618 MHz, 62.5 kHz, SF8, 4/8.
type rival struct {
	name              string
	sf                int
	bandwidth, offset float64
	// survives and fatal are how much louder than the link it may be, in dB,
	// with a clear answer in both modes.
	survives, fatal float64
}

// heardUnder counts the frames of 20 that arrive while a rival is on the air.
func heardUnder(mode engine.RFMode, r rival, louder float64) int {
	return heardWith(mode, r, louder, engine.Realism{})
}

func heardWith(mode engine.RFMode, r rival, louder float64, real engine.Realism) int {
	heard := 0
	for seed := uint64(1); seed <= 20; seed++ {
		e := engine.New(flat{100}, engine.Config{StepMs: 10, Seed: seed * 7919, RFMode: mode, Realism: real})
		for i, name := range []string{"a", "b", "rival"} {
			n := node(name, 56.7, -3.9+[]float64{0, 0.2, 0.4}[i], 14)
			n.Radio.CentreHz, n.Radio.BandwidthHz = 869.618e6, 62500
			n.Radio.SpreadFactor, n.Radio.CodingRate = 8, 4
			if name == "rival" {
				n.TxPowerDBm += louder
				n.Radio.CentreHz += r.offset
				n.Radio.BandwidthHz, n.Radio.SpreadFactor = r.bandwidth, r.sf
			}
			e.Add(n, nil)
		}
		long, short := make([]byte, 250), make([]byte, 40)
		for i := range long {
			long[i] = byte(91 + i*29 + int(seed)*7)
		}
		for i := range short {
			short[i] = byte(37 + i*11 + int(seed)*3)
		}
		_ = e.Run(context.Background(), 10)
		e.InjectFrame(2, long)
		_ = e.Run(context.Background(), 60)
		e.InjectFrame(0, short)
		_ = e.Run(context.Background(), 20000)
		for _, ev := range e.Events() {
			if ev.From == "a" && ev.To == "b" && ev.Kind == "rx" {
				heard++
			}
		}
		_ = e.Close()
	}
	return heard
}

func TestOtherNetworksInterfereInBothModes(t *testing.T) {
	for _, r := range []rival{
		{"UK Meshtastic over MeshCore", 11, 250000, -93000, 14, 23},
		{"another spreading factor", 10, 62500, 0, 11, 19},
		{"the channel next door", 8, 62500, 62500, 35, 45},
		{"half a channel along", 8, 62500, 31250, -6, 10},
		{"a megahertz away", 8, 62500, 1e6, 70, 100},
	} {
		for _, mode := range []engine.RFMode{engine.RFWaveform, engine.RFCalculated} {
			if got := heardUnder(mode, r, r.survives); got < 17 {
				t.Errorf("%s, %s, %.0f dB louder: %d of 20 arrived, want nearly all", mode, r.name, r.survives, got)
			}
			if got := heardUnder(mode, r, r.fatal); got > 3 {
				t.Errorf("%s, %s, %.0f dB louder: %d of 20 arrived, want nearly none", mode, r.name, r.fatal, got)
			}
		}
	}
}
