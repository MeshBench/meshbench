package engine

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// heardOff is how many of 20 loud frames a radio at 62.5 kHz takes from one that
// is offHz away, set there or put there by its crystal.
func heardOff(t *testing.T, mode RFMode, sf int, bw, offHz float64, crystal bool) int {
	t.Helper()
	e := New(flatEarth{}, Config{StepMs: 10, Seed: 3, RFMode: mode})
	defer func() { _ = e.Close() }()
	const mhz = 869.618
	setTo := mhz*1e6 + offHz
	if crystal {
		setTo = mhz * 1e6
		apart := oscOffsetPPM("a", 1) - oscOffsetPPM("b", 1)
		e.Config.Realism.OscillatorPPM = offHz / mhz / apart
	}
	for i, name := range []string{"a", "b"} {
		at := mhz * 1e6
		if i == 0 {
			at = setTo
		}
		n := scenario.Node{Name: name, Kind: scenario.SimpleRepeater, TxPowerDBm: 10, HeightAGLm: 10,
			Radio: scenario.RadioConfig{CentreHz: at, BandwidthHz: bw, SpreadFactor: sf, CodingRate: 4}}
		n.Position.Lat, n.Position.Lon = 56.7, -3.9+0.01*float64(i)
		e.Add(n, nil)
	}
	got := 0
	for i := range 20 {
		e.InjectFrame(0, []byte{1, 2, 3, 4, byte(i)})
		_ = e.Run(context.Background(), e.NowMs()+uint32(e.phyAt(e.nodes[0]).airtimeMs(5))+200)
	}
	for _, ev := range e.Events() {
		if ev.Kind == "rx" && ev.To == "b" {
			got++
		}
	}
	return got
}

// The datasheet allows a quarter of the bandwidth either way for nothing, and
// 50 ppm at SF12, whichever is less.
func TestARadioALittleOffFrequencyIsHeard(t *testing.T) {
	for _, c := range []struct {
		name      string
		sf        int
		bw, offHz float64
		want      int
	}{
		{"5 kHz off", 8, 62500, 5e3, 20},
		{"5 kHz off, below", 8, 62500, -5e3, 20},
		{"15 kHz off", 8, 62500, 15e3, 20},
		{"16.5 kHz off", 8, 62500, 16.5e3, 0},
		{"40 kHz off at SF12 and 250 kHz", 12, 250e3, 40e3, 20},
		{"50 kHz off at SF12 and 250 kHz", 12, 250e3, 50e3, 0},
	} {
		for _, mode := range []RFMode{RFCalculated, RFWaveform} {
			for _, crystal := range []bool{false, true} {
				if got := heardOff(t, mode, c.sf, c.bw, c.offHz, crystal); got != c.want {
					t.Errorf("%s, %s, crystal %v: heard %d of 20, want %d", c.name, mode, crystal, got, c.want)
				}
			}
		}
	}
}
