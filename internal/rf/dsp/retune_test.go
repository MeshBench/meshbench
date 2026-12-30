package dsp

import (
	"math"
	"testing"
)

func randomFrame(sf int) []complex128 {
	var symbols []int
	for i := range 40 {
		symbols = append(symbols, (i*37+11)%SamplesPerSymbol(sf))
	}
	return Modulator{SF: sf}.Modulate(symbols)
}

// A receiver takes the share of the power that falls in its own channel.
func TestRetuneKeepsTheSharedPart(t *testing.T) {
	for _, c := range []struct{ tx, offset, rx, want float64 }{
		{62500, 0, 62500, 1},
		{250000, 0, 62500, 0.25},
		{250000, -93000, 62500, 0.25}, // MeshCore under UK Meshtastic
		{62500, 93000, 250000, 1},     // and the other way round
		{125000, 62500, 125000, 0.5},
		{125000, 200000, 125000, 0},
	} {
		got := SignalPower(Retune(randomFrame(9), c.tx, c.offset, c.rx))
		if math.Abs(got-c.want) > 0.06 {
			t.Errorf("%v Hz seen %v Hz off by %v Hz: power %.3f, want %.3f",
				c.tx, c.offset, c.rx, got, c.want)
		}
	}
}

// Moved to a wider channel and back, a signal is still the same signal.
func TestRetuneThereAndBack(t *testing.T) {
	const sf = 8
	sent := Modulator{SF: sf}.Modulate([]int{3, 200, 77, 128, 9, 45})
	back := Retune(Retune(sent, 62500, 50000, 250000), 250000, -50000, 62500)
	got := Demodulator{SF: sf}.Demodulate(back)
	for i, want := range []int{3, 200, 77, 128, 9, 45} {
		if got[i] != want {
			t.Fatalf("symbol %d came back as %d, want %d", i, got[i], want)
		}
	}
}

// The datasheet's own numbers: how much louder a tone may be before it stops a
// signal 3 dB over the limit, which is when it adds as much as the noise.
func TestSelectivityIsTheDatasheets(t *testing.T) {
	for _, c := range []struct {
		name         string
		sf           int
		offset, want float64
	}{
		{"adjacent, SF7", 7, 1.5 * 125000, 60},
		{"adjacent, SF12", 12, 1.5 * 125000, 72},
		{"1 MHz, SF12", 12, 1e6, 88},
		{"2 MHz, SF12", 12, 2e6, 90},
		{"10 MHz, SF12", 12, 10e6, 99},
	} {
		wanted := LimitSNRdB(c.sf) + 3
		if got := SelectivityDB(c.offset-62500, 125000) - wanted; math.Abs(got-c.want) > 1.5 {
			t.Errorf("%s: %.1f dB, want %.1f", c.name, got, c.want)
		}
	}
}
