// The receiver front end: finding a frame in samples nobody aligned.
//
// Everything before this file assumed the engine's gift of perfect timing.
// A real SX126x gets IQ and nothing else: it finds the preamble by watching
// dechirped energy hold still, reads the sync word, and splits timing error
// from frequency error using the SFD's downchirps - an upchirp moves one way
// under both errors, a downchirp moves opposite ways, so two measurements
// separate what one cannot.
package dsp

import (
	"cmp"
	"math"
	"math/cmplx"
	"slices"
)

// FrameLayout is where a LoRa frame's parts sit in a sample stream, in
// symbols: preamble upchirps, two sync-word upchirps, 2.25 downchirp SFD,
// then data. The 2.25 is RadioLib's sfCoeff1 = 4.25 minus the two sync
// symbols - the airtime formula and this layout describe the same frame.
type FrameLayout struct {
	SF       int
	Preamble int
	SyncA    int // sync-word symbol values, upper-nibble convention
	SyncB    int
}

// StandardSync is the private-network sync word 0x12 as two symbol values:
// each nibble times eight, independent of SF - measured off the air from a
// real SX126x (goldencap capture, 2026-08-18), not taken from any document.
func StandardSync(sf int) (int, int) {
	return SyncSymbols(PrivateSyncWord, sf)
}

// PrivateSyncWord is the sync word a chip comes up on, as its two registers
// hold it: 0x12, with a 4 after each nibble.
const PrivateSyncWord = 0x1424

// syncStep is how far apart two sync-word symbols are, in bins.
const syncStep = 8

// SyncSymbols is a sync word, as the chip's registers hold it, as the two
// symbols sent on air. The low nibble of each register is not sent, and SF5 and
// SF6 have too few values for all of the other, so it wraps.
func SyncSymbols(word uint16, sf int) (int, int) {
	n := SamplesPerSymbol(sf)
	return int(word>>12) * syncStep % n, int(word>>4&0xF) * syncStep % n
}

// sfdSamples is the SFD's length in samples: 2.25 downchirp symbols.
func sfdSamples(sf int) int { return SamplesPerSymbol(sf) * 9 / 4 }

// PreambleDetectSymbols is how many consecutive stable dechirped windows
// Detect needs before it calls a preamble a preamble and commits.
//
// Exported because the engine's demodulator-lock model paces itself by the
// same figure: the locking contest between two near-simultaneous packets
// lasts exactly as long as the detector takes to commit, and two copies of
// that number would drift. Measurement literature on real chips puts the
// commit at about four symbols; our detector wants five, and the engine
// mirrors the chain it stands in for rather than the paper.
const PreambleDetectSymbols = 5

// BlankSymbols is how many plain upchirps sit between the start of frame and the
// data: two at SF5 and SF6, which is the 6.25 in RadioLib's airtime formula.
func BlankSymbols(sf int) int {
	if sf < 7 {
		return 2
	}
	return 0
}

// DataStart is the sample index of the first data symbol.
func (l FrameLayout) DataStart() int {
	return (l.Preamble+2+BlankSymbols(l.SF))*SamplesPerSymbol(l.SF) + sfdSamples(l.SF)
}

// FrameSamples renders a whole frame: preamble, sync word, SFD, data.
//
// The one modulator every consumer shares - the verdict path, the waterfall
// and the SDR observers all get their samples from here.
func (l FrameLayout) FrameSamples(data []int) []complex128 {
	m := Modulator{SF: l.SF}
	n := SamplesPerSymbol(l.SF)
	out := make([]complex128, 0, l.DataStart()+len(data)*n)
	for i := 0; i < l.Preamble; i++ {
		out = append(out, m.BaseUpchirp()...)
	}
	out = append(out, m.ModulateSymbol(l.SyncA)...)
	out = append(out, m.ModulateSymbol(l.SyncB)...)
	down := downchirpFor(l.SF)
	out = append(out, down...)
	out = append(out, down...)
	out = append(out, down[:n/4]...)
	for range BlankSymbols(l.SF) {
		out = append(out, m.BaseUpchirp()...)
	}
	for _, s := range data {
		out = append(out, m.ModulateSymbol(s)...)
	}
	return out
}

// downchirpFor is the conjugate of the base upchirp - the SFD's sweep.
func downchirpFor(sf int) []complex128 {
	base := baseFor(sf)
	out := make([]complex128, len(base))
	for i, v := range base {
		out[i] = cmplx.Conj(v)
	}
	return out
}

// Sync is one detection: where the frame starts and how far off frequency it
// arrived, as the receiver estimated them - not as the engine knows them.
type Sync struct {
	// DataStart is the sample index of the first data symbol.
	DataStart int
	// CFOBins is the integer carrier-frequency offset, in FFT bins, and
	// CFOFraction what is left over, from -0.5 to 0.5.
	CFOBins     int
	CFOFraction float64
	// PreambleConfidence is the dechirped peak-to-second-peak ratio at lock -
	// the demodulator's own confidence measure, kept as telemetry.
	PreambleConfidence float64
}

// Detect finds a frame in iq that carries layout's sync word, or reports that
// no receiver honestly could. layout is the receiver's own: its preamble is how
// long it waits for the frame to start once it has found one. A lock that comes
// to nothing, or is on another network's frame, starts the search again.
func Detect(iq []complex128, layout FrameLayout) (Sync, bool) {
	for at := 0; at < len(iq); {
		s, next, ok := detectFrom(iq, layout, at)
		if ok || next <= at {
			return s, ok
		}
		at = next
	}
	return Sync{}, false
}

// detectFrom is one attempt at Detect from a sample onwards. When it locks and
// fails, next is where the receiver starts looking again.
//
// The search dechirps symbol-sized windows and looks for the preamble's
// signature: consecutive windows whose peak bin holds still. The SFD's
// downchirps then pin the boundary: dechirped against an upchirp reference
// they peak at the mirrored bin, so bin_up + bin_down separates frequency
// error from timing error (bin_up = cfo + sto, bin_down = cfo - sto).
func detectFrom(iq []complex128, layout FrameLayout, from int) (s Sync, next int, ok bool) {
	sf := layout.SF
	n := SamplesPerSymbol(sf)
	need := PreambleDetectSymbols // consecutive stable windows to call it a preamble
	if layout.Preamble < need+1 {
		need = layout.Preamble - 1
	}

	d := Demodulator{SF: sf}
	scratch := make([]complex128, n)
	run, runBin, foundAt := 0, -1, -1
	var confAtLock float64
	for at := from; at+n <= len(iq); at += n {
		bin, conf := d.DemodulateSymbolInto(scratch, iq[at:at+n])
		near := bin == runBin || bin == (runBin+1)%n || (bin+1)%n == runBin
		if near {
			run++
		} else {
			run, runBin = 1, bin
		}
		if run >= need {
			foundAt = at - (need-1)*n
			confAtLock = conf
			break
		}
	}
	if foundAt < 0 {
		return Sync{}, 0, false
	}

	fraction := cfoFraction(iq[foundAt:foundAt+need*n], sf)
	iq = slices.Clone(iq)
	CorrectCFO(iq, sf, fraction)

	// The preamble's own bin is cfo+sto folded together; the SFD separates
	// them. Search forward for the downchirps: dechirping a downchirp with
	// the upchirp reference concentrates at the mirror bin.
	up := baseFor(sf)
	next = 0
	giveUp := foundAt + (layout.Preamble+6)*n
	for at := foundAt + need*n; at+n <= len(iq) && at < giveUp; at += n {
		// A window is a downchirp when conjugate-dechirping (multiplying by
		// the base chirp itself) concentrates its energy - and, decisively,
		// when it concentrates MORE that way than as an upchirp. A strong
		// noisy preamble can pass a bare peak-over-mean test in the down
		// view; a real capture proved it, so the ratio is the judge now.
		_, upConfHere := (Demodulator{SF: sf}).DemodulateSymbolInto(scratch, iq[at:at+n])
		var upPeak float64
		for _, v := range scratch {
			p := real(v)*real(v) + imag(v)*imag(v)
			if p > upPeak {
				upPeak = p
			}
		}
		_ = upConfHere
		for i := 0; i < n; i++ {
			scratch[i] = iq[at+i] * up[i]
		}
		FFT(scratch)
		peak, mean := peakAndMean(scratch)
		if peak > 6*mean && peak > 2.5*upPeak {
			// A burst of noise can pass for one, so a start that does not lead
			// to the sync word leaves the search going.
			if start, cfo, ok := startFrom(iq, layout, at, runBin, argmax(scratch)); ok {
				return Sync{DataStart: start + BlankSymbols(sf)*n, CFOBins: cfo, CFOFraction: fraction, PreambleConfidence: confAtLock}, 0, true
			}
			if next == 0 {
				next = at + n
			}
		}
	}
	if next == 0 {
		next = giveUp
	}
	return Sync{}, next, false
}

// startFrom works out where the data starts from one downchirp and the
// preamble's bin, and reports whether layout's sync word is before it.
func startFrom(iq []complex128, layout FrameLayout, sfdStart, binUp, binDown int) (start, cfoBins int, ok bool) {
	sf := layout.SF
	n := SamplesPerSymbol(sf)
	scratch := make([]complex128, n)
	// Under this dechirp convention, calibrated by test rather than derived
	// on paper: bin_up = cfo - sto and bin_down = cfo + sto. Two equations,
	// two unknowns - the entire reason the SFD's downchirps exist.
	su, sd := signedBin(binUp, n), signedBin(binDown, n)
	cfo := (su + sd) / 2
	sto := (sd - su) / 2

	// A timing offset past half a symbol aliases sto by a whole symbol -
	// the two bins wrap together, which leaves cfo exact and sto ambiguous
	// by +-n. The frame itself resolves it: the true data start dechirps
	// into one concentrated bin, the aliased candidates land on the SFD's
	// tail or straddle two symbols and smear. Three FFTs settle it.
	base := sfdStart + sfdSamples(sf) + sto
	d2 := Demodulator{SF: sf}
	upConf := func(at int) float64 {
		if at < 0 || at+n > len(iq) {
			return 0
		}
		win := iq[at : at+n]
		if cfo != 0 {
			// Judge on CFO-corrected samples, or the offset costs every
			// candidate the same concentration and decides nothing.
			corrected := make([]complex128, n)
			copy(corrected, win)
			CorrectCFO(corrected, sf, float64(cfo))
			win = corrected
		}
		_, conf := d2.DemodulateSymbolInto(scratch, win)
		return conf
	}
	// A candidate on any symbol boundary dechirps cleanly, so concentration
	// alone cannot choose between starts a whole symbol apart. What can is
	// the window before it: the true start is preceded by the SFD's
	// downchirps, which dechirp-as-upchirp into mush; a one-late candidate
	// is preceded by data symbol zero, which is pristine.
	//
	// Near the noise floor that alone picks a start one symbol late about one
	// time in ten, so the sync word has the last say: it is only where it
	// should be for the true start.
	cands := []int{base - n, base, base + n}
	score := make(map[int]float64, len(cands))
	for _, c := range cands {
		score[c] = upConf(c) - upConf(c-n)
	}
	slices.SortStableFunc(cands, func(a, b int) int { return cmp.Compare(score[b], score[a]) })
	for _, c := range cands {
		start, cfo := alignTo(iq, sf, c, cfo)
		if syncMatches(iq, layout, start, cfo) {
			return start, cfo, true
		}
	}
	return 0, 0, false
}

// alignTo finishes a coarse start to the sample, and the frequency offset with
// it. A boundary off by one sample shifts every data bin by one and garbles the
// whole decode. At each slip the aligned preamble upchirps measure cfo - sto
// and the aligned SFD downchirps measure cfo + sto; the slip that zeroes the
// residual sto is the boundary, and the half-sum there is the exact CFO. Four
// upchirps and both downchirps are added up, each weighing the same, so losing
// one to a burst costs nothing.
func alignTo(iq []complex128, sf, dataStart, cfo int) (start, cfoBins int) {
	n := SamplesPerSymbol(sf)
	up, down, scratch := baseFor(sf), downchirpFor(sf), make([]complex128, n)
	power := make([]float64, n)
	peakBin := func(at, symbols int, against []complex128) int {
		clear(power)
		for k := range symbols {
			energy := 0.0
			for i := range n {
				v := iq[at+k*n+i]
				energy += real(v)*real(v) + imag(v)*imag(v)
				scratch[i] = v * against[i]
			}
			if energy == 0 {
				continue
			}
			FFT(scratch)
			for i, v := range scratch {
				power[i] += (real(v)*real(v) + imag(v)*imag(v)) / energy
			}
		}
		return slices.Index(power, slices.Max(power))
	}
	best := 1 << 30
	start, cfoBins = dataStart, cfo
	for delta := -2; delta <= 2; delta++ {
		sfdAt := dataStart + delta - sfdSamples(sf)
		preAt := sfdAt - 6*n
		if preAt < 0 || sfdAt+2*n > len(iq) {
			continue
		}
		suf, sdf := signedBin(peakBin(preAt, 4, down), n), signedBin(peakBin(sfdAt, 2, up), n)
		residual := max(sdf-suf, suf-sdf)
		if residual < best {
			best, start, cfoBins = residual, dataStart+delta, (suf+sdf)/2
		}
	}
	return start, cfoBins
}

// syncMatches reads the two symbols before the SFD and reports whether they are
// layout's sync word. Each is one of a few values, so the strongest of those
// is taken rather than the strongest bin.
func syncMatches(iq []complex128, layout FrameLayout, dataStart, cfoBins int) bool {
	n := SamplesPerSymbol(layout.SF)
	at := dataStart - sfdSamples(layout.SF) - 2*n
	if at < 0 || at+2*n > len(iq) {
		return false
	}
	d := Demodulator{SF: layout.SF}
	win, spectrum := make([]complex128, n), make([]complex128, n)
	for i, want := range [2]int{layout.SyncA, layout.SyncB} {
		copy(win, iq[at+i*n:at+(i+1)*n])
		CorrectCFO(win, layout.SF, float64(cfoBins))
		d.DemodulateSymbolInto(spectrum, win)
		best, got := -1.0, 0
		for v := 0; v < min(16*syncStep, n); v += syncStep {
			for _, bin := range [3]int{(v + n - 1) % n, v, (v + 1) % n} {
				c := spectrum[bin]
				if p := real(c)*real(c) + imag(c)*imag(c); p > best {
					best, got = p, v
				}
			}
		}
		if got != want {
			return false
		}
	}
	return true
}

// Correct removes the frequency offset a detection measured, in place.
func (s Sync) Correct(iq []complex128, sf int) {
	CorrectCFO(iq, sf, float64(s.CFOBins)+s.CFOFraction)
}

// CorrectCFO removes a frequency offset, in FFT bins, in place.
func CorrectCFO(iq []complex128, sf int, bins float64) {
	if bins == 0 {
		return
	}
	step := -2 * math.Pi * bins / float64(SamplesPerSymbol(sf))
	for i := range iq {
		s, c := math.Sincos(step * float64(i))
		iq[i] *= complex(c, s)
	}
}

// cfoFraction measures the part of a frequency offset smaller than a bin. A
// preamble repeats every symbol, so its peak turns by exactly that fraction of
// a circle from one to the next, wherever the windows fall.
func cfoFraction(preamble []complex128, sf int) float64 {
	n := SamplesPerSymbol(sf)
	d := Demodulator{SF: sf}
	last, cur, sum := make([]complex128, n), make([]complex128, n), complex(0, 0)
	d.DemodulateSymbolInto(last, preamble)
	for at := n; at+n <= len(preamble); at += n {
		peak, _ := d.DemodulateSymbolInto(cur, preamble[at:at+n])
		for _, bin := range [3]int{(peak + n - 1) % n, peak, (peak + 1) % n} {
			sum += cur[bin] * cmplx.Conj(last[bin])
		}
		last, cur = cur, last
	}
	return cmplx.Phase(sum) / (2 * math.Pi)
}

// signedBin folds a bin index into the signed range around zero.
func signedBin(b, n int) int {
	if b > n/2 {
		return b - n
	}
	return b
}

func peakAndMean(spectrum []complex128) (peak, mean float64) {
	for _, v := range spectrum {
		p := real(v)*real(v) + imag(v)*imag(v)
		mean += p
		if p > peak {
			peak = p
		}
	}
	mean /= float64(len(spectrum))
	return peak, mean
}

func argmax(spectrum []complex128) int {
	best, at := -1.0, 0
	for i, v := range spectrum {
		p := real(v)*real(v) + imag(v)*imag(v)
		if p > best {
			best, at = p, i
		}
	}
	return at
}

// CADBusy is the chip's channel-activity question asked of one symbol of IQ:
// does dechirped energy concentrate the way a chirp's does? A peak-to-mean
// test, because that is what the silicon's CAD is - the chip detects, it
// does not decode, and detection several dB below the demodulation floor is
// the whole reason listen-before-talk works.
func CADBusy(iq []complex128, sf int) bool {
	n := SamplesPerSymbol(sf)
	if len(iq) < n {
		return false
	}
	base := baseFor(sf)
	scratch := make([]complex128, n)
	for i := 0; i < n; i++ {
		scratch[i] = iq[i] * complex(real(base[i]), -imag(base[i]))
	}
	FFT(scratch)
	peak, mean := peakAndMean(scratch)
	// Peak-to-mean, not peak-to-second: detection has to work below the
	// decode floor, where the second-highest bin is already noise's own
	// maximum. Noise's expected peak over N bins sits near ln(N) times the
	// mean - about 5 to 8 across SF7..12 - while a chirp at the decode floor
	// concentrates 20x or more. Twelve splits the two with margin on both
	// sides, which is exactly the kind of threshold a real CAD block is.
	if sf < 7 { // Fewer bins: noise peaks lower, and so does a chirp.
		return peak > 8*mean
	}
	return peak > 12*mean
}
