package dsp

import "testing"

// A burst of noise takes a frame at its sync word or over both downchirps, and
// nowhere else before the data.
func TestABurstOnlyMattersFromTheSyncWord(t *testing.T) {
	const tries = 100
	a, b := StandardSync(8)
	l := FrameLayout{SF: 8, Preamble: 32, SyncA: a, SyncB: b}
	n := SamplesPerSymbol(8)
	data := make([]int, 20)
	for _, c := range []struct {
		name  string
		from  float64 // symbols before the data
		found bool
	}{
		{"early preamble", -20, true},
		{"last of the preamble", -5.25, true},
		{"first sync symbol", -4.25, false},
		{"second sync symbol", -3.25, false},
		{"first downchirp", -2.25, true},
		{"second downchirp", -1.25, true},
		{"across both downchirps", -1.75, false},
	} {
		found := 0
		for k := range uint64(tries) {
			iq := l.FrameSamples(data)
			Philox{Seed: 3}.AddAWGN(iq, 0.05, k*100_000)
			at := l.DataStart() + int(c.from*float64(n))
			Philox{Seed: 4}.AddAWGN(iq[at:at+n], 1000, k*100_000)
			if s, ok := Detect(iq, l); ok && s.DataStart == l.DataStart() && s.CFOBins == 0 {
				found++
			}
		}
		if got := float64(found) / tries; c.found && got < 0.95 || !c.found && got > 0.15 {
			t.Errorf("%s: %.2f found", c.name, got)
		}
	}
}
