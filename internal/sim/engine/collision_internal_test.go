package engine

import (
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/rf/lora"
)

// The repair rule is the interleaver's guarantee, not a guess, so it is worth
// pinning to the guarantee's own wording: one destroyed symbol costs every
// codeword in its block exactly one bit, and Hamming corrects one bit at CR
// 4/7 and 4/8, detects at 4/6 and does nothing at 4/5.
func TestDamageFollowsTheInterleaver(t *testing.T) {
	const all = ^uint64(0)
	at := func(cr int) phy { return phy{sf: 8, bandwidthHz: 62_500, codingRate: cr} }
	for _, c := range []struct {
		name       string
		cr         int
		lost       map[int]uint64
		fatal, hdr bool
	}{
		{"nothing lost", 1, nil, false, false},
		{"one symbol, repaired at 4/7", 3, map[int]uint64{20: all}, false, false},
		{"one symbol, repaired at 4/8", 4, map[int]uint64{20: all}, false, false},
		{"one symbol, not repaired at 4/6", 2, map[int]uint64{20: all}, true, false},
		{"one symbol, not repaired at 4/5", 1, map[int]uint64{20: all}, true, false},
		{"the parity symbol at 4/5", 1, map[int]uint64{22: all}, false, false},
		{"all four parity symbols at 4/8", 4, map[int]uint64{20: all, 21: all, 22: all, 23: all}, false, false},
		{"two symbols of one block", 4, map[int]uint64{16: all, 17: all}, true, false},
		{"two symbols either side of a block's end", 4, map[int]uint64{15: all, 16: all}, false, false},
		{"one in each of six blocks", 4, map[int]uint64{3: all, 9: all, 17: all, 25: all, 33: all, 41: all}, false, false},
		{"two in one block with different bits wrong", 4, map[int]uint64{16: 0x0f, 17: 0x70}, false, false},
		{"the header, which is always at 4/8", 1, map[int]uint64{2: all}, false, false},
		{"two of the header's", 1, map[int]uint64{2: all, 3: all}, true, true},
		{"two of the header's block, past the header", 4, map[int]uint64{2: 1 << 3, 3: 1 << 2}, true, false},
		{"a needed symbol of the preamble", 1, map[int]uint64{-6: all}, true, false},
		{"a symbol of the sync word", 4, map[int]uint64{syncB: all}, true, false},
		{"one of the two downchirps", 1, map[int]uint64{downchirp1: all}, false, false},
		{"both downchirps", 4, map[int]uint64{downchirp1: all, downchirp2: all}, true, false},
		{"two in the padding of the last block", 4, map[int]uint64{88: 1 << 7, 89: 1 << 7}, false, false},
	} {
		// 40 bytes and a CRC: 83 codewords after the first block, 3 in the last.
		d := damageFrom(c.lost, 40, at(c.cr))
		if d.fatal != c.fatal || d.headerLost != c.hdr {
			t.Errorf("%s: fatal %v, header lost %v", c.name, d.fatal, d.headerLost)
		}
	}
}

// The constant that decides which packets survive a collision, measured
// against the receive chain it is supposed to be a fast twin of.
//
// Two real frames go into one window at a sweep of power ratios, and the
// question asked of our own demodulator is the only one that matters: from how
// far ahead does the stronger one come back intact? If the answer drifts from
// captureThresholdDB, the calculated path is quietly deciding collisions on a
// number the physics does not support - which is exactly the class of thing
// this project treats as a bug rather than a tuning preference.
func TestCaptureThresholdMatchesTheDemodulator(t *testing.T) {
	const (
		sf   = 8
		bw   = 125e3
		cr   = 4
		seed = 4417
	)
	p := phy{sf: sf, bandwidthHz: bw, codingRate: cr}
	params := p.loraParams(0)

	frame := make([]byte, 24)
	for i := range frame {
		frame[i] = byte(13 + i*7)
	}
	other := make([]byte, 24)
	for i := range other {
		other[i] = byte(211 - i*5)
	}

	// Swept across alignments, not just the easy one. Two symbol-aligned
	// chirps put two clean peaks in the FFT and the stronger wins from almost
	// nothing ahead - which is the best case, not the usual one. An interferer
	// landing part-way through a symbol smears across bins instead, and that
	// is what a real collision does, so the threshold has to be the lead that
	// works whatever the offset.
	n := dsp.SamplesPerSymbol(sf)
	offsets := []int{0, n / 8, n / 4, n / 3, n / 2, (2 * n) / 3, (3 * n) / 4, n + n/5}

	measured := math.Inf(1)
	for lead := 0.0; lead <= 30.0; lead += 0.5 {
		all := true
		for _, off := range offsets {
			if !decodesThrough(t, frame, other, p, params, lead, off, seed) {
				all = false
				break
			}
		}
		if all {
			measured = lead
			break
		}
	}
	if math.IsInf(measured, 1) {
		t.Fatal("the demodulator never captured, even 30 dB ahead: the chain is broken")
	}
	t.Logf("our receive chain captures from %.1f dB ahead, across %d alignments; "+
		"the calculated path requires %d dB, as real hardware does",
		measured, len(offsets), captureThresholdDB)

	// Our chain has no oscillator error and no quantisation, so it needs less
	// of a lead than a real radio. The constant is the radio's, and has to stay
	// above ours.
	if measured > float64(captureThresholdDB) {
		t.Fatalf("our receive chain needs %.1f dB of lead to capture but the "+
			"calculated path assumes %d dB is enough: the fast twin is now more "+
			"forgiving than the physics it stands in for", measured, captureThresholdDB)
	}
}

// decodesThrough sums a wanted frame and an interferer at a given power lead
// and reports whether the full receive chain recovers the wanted bytes.
func decodesThrough(t *testing.T, want, interferer []byte, p phy,
	params lora.Params, leadDB float64, offset int, seed uint64) bool {
	t.Helper()

	wanted := frameSamples(want, p)
	noise := frameSamples(interferer, p)

	// Unit-amplitude chirps: the lead is applied to the interferer as
	// attenuation, so the wanted signal keeps its scale and the ratio is
	// exactly leadDB.
	scale := math.Pow(10, -leadDB/20)
	sum := make([]complex128, len(wanted))
	copy(sum, wanted)
	for i := offset; i < len(sum); i++ {
		if j := i - offset; j < len(noise) {
			sum[i] += noise[j] * complex(scale, 0)
		}
	}
	// A little thermal noise, so this is a receiver rather than an algebra
	// exercise: well below the demodulator floor, deterministic in seed.
	rng := dsp.Philox{Seed: seed}
	rng.AddAWGN(sum, 1e-4, 0)

	sync, locked := dsp.Detect(sum, frameLayout(p))
	if !locked {
		return false
	}
	sync.Correct(sum, p.sf)
	d := dsp.Demodulator{SF: p.sf}
	n := dsp.SamplesPerSymbol(p.sf)
	scratch := make([]complex128, n)
	var shifts []int
	for at := sync.DataStart; at+n <= len(sum); at += n {
		got, _ := d.DemodulateSymbolInto(scratch, sum[at:at+n])
		shifts = append(shifts, got)
	}
	payload, ok, _ := lora.Decode(params, shifts)
	if !ok || len(payload) != len(want) {
		return false
	}
	for i := range want {
		if payload[i] != want[i] {
			return false
		}
	}
	return true
}
