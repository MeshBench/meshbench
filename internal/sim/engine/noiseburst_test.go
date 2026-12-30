package engine

import (
	"context"
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/rf/antenna"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func besideASource(mode RFMode, duty, lastsMs, dBm float64) *Engine {
	e := threeOnOneChannel(mode)
	e.Add(scenario.Node{Name: "meter", Kind: scenario.Emitter, TxPowerDBm: dBm, EmitterDutyPct: duty, EmitterBurstMs: lastsMs,
		HeightAGLm: 10, Position: scenario.LatLon{Lat: 56.701, Lon: -3.88},
		Radio:   scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62_500},
		Antenna: antenna.Mounted{Pattern: antenna.Dipole{}, Polarisation: "vertical"}}, nil)
	return e
}

// A source is on for its share of the time, in bursts of the same length.
func TestBurstsFillTheirShareOfTheTime(t *testing.T) {
	for _, duty := range []float64{1, 10, 50, 90} {
		e := besideASource(RFCalculated, duty, 100, 20)
		const span = 2_000_000
		var on uint32
		for _, b := range e.burstsAt(1, 0, span) {
			on += b.to - b.from
		}
		if got := 100 * float64(on) / span; math.Abs(got-duty) > 0.02*duty {
			t.Errorf("%.0f%%: on for %.2f%%", duty, got)
		}
	}
	if got := besideASource(RFCalculated, 100, 100, 20).burstsAt(1, 0, 10_000); len(got) != 0 {
		t.Errorf("a source that never stops came in %d bursts", len(got))
	}
}

func readBeside(t *testing.T, mode RFMode, duty, lastsMs, dBm float64, frames int) float64 {
	t.Helper()
	e := besideASource(mode, duty, lastsMs, dBm)
	rx := 0
	for i := 0; i < frames; i++ {
		before := len(e.Events())
		e.InjectFrame(0, []byte{byte(i), byte(i >> 8), 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16})
		if err := e.Run(context.Background(), e.nowMs+1370); err != nil {
			t.Fatal(err)
		}
		for _, ev := range e.Events()[before:] {
			if ev.Kind == "rx" && ev.To == "b" {
				rx++
			}
		}
	}
	return float64(rx) / float64(frames)
}

// A strong source on for a tenth of the time spoils the frames it lands on and
// leaves the rest, and a faint one spoils none.
func TestAPartTimeSourceSpoilsWhatItLandsOn(t *testing.T) {
	bothModes(t, func(t *testing.T, m RFMode) {
		const frames = 300
		e := besideASource(m, 10, 100, 20)
		air := e.phyAt(e.nodes[0]).airtimeMs(16)
		// All but the first 24 symbols of the preamble have to be clear.
		want := 1 - (air-24*4.096+100)/(100*10)
		if got := readBeside(t, m, 10, 100, 20, frames); math.Abs(got-want) > 0.15 {
			t.Errorf("strong: %.2f read, want about %.2f", got, want)
		}
		if got := readBeside(t, m, 100, 100, 20, 20); got != 0 {
			t.Errorf("never off: %.2f read", got)
		}
		if got := readBeside(t, m, 10, 100, -60, 50); got != 1 {
			t.Errorf("faint: %.2f read", got)
		}
	})
}

// The chip reads the source's power while it is on, and the noise while not.
func TestABurstIsInTheChannelLevel(t *testing.T) {
	e := besideASource(RFCalculated, 10, 100, 20)
	b := e.burstsAt(1, 0, 5000)[0]
	during, after := e.ChannelLevelForTest((b.from+b.to)/2, 1), e.ChannelLevelForTest(b.to+1, 1)
	if during-after < 20 {
		t.Errorf("%.1f dBm during a burst and %.1f after", during, after)
	}
}

// Short bursts and long ones cost calculated mode about what they cost the real
// receive chain, down to ones that cover only part of a symbol.
func TestBurstsCostBothModesTheSame(t *testing.T) {
	if testing.Short() {
		t.Skip("reads a few thousand frames")
	}
	for _, c := range []struct{ duty, lastsMs float64 }{{1, 2}, {1, 10}, {3, 1}, {3, 4}, {3, 10}, {3, 50}, {10, 4}, {10, 50}} {
		calc := readBeside(t, RFCalculated, c.duty, c.lastsMs, 20, 600)
		wave := readBeside(t, RFWaveform, c.duty, c.lastsMs, 20, 600)
		if math.Abs(calc-wave) > 0.08 {
			t.Errorf("%.0f%% in bursts of %.0f ms: %.2f read calculated, %.2f in waveform", c.duty, c.lastsMs, calc, wave)
		}
	}
}
