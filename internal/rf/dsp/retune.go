package dsp

import (
	"math"
	"math/cmplx"
)

// Retune is what a receiver bandwidth rxHz wide, tuned offsetHz below the
// sender, samples of a signal txHz wide: the part inside both, at the
// receiver's rate. samples are at the sender's, one per hertz.
func Retune(samples []complex128, txHz, offsetHz, rxHz float64) []complex128 {
	// The shared band, around the sender's centre.
	lo := max(-offsetHz-rxHz/2, -txHz/2)
	hi := min(-offsetHz+rxHz/2, txHz/2)
	width, centre := hi-lo, (hi+lo)/2
	n := int(math.Ceil(float64(len(samples)) * rxHz / txHz))
	out := make([]complex128, n)
	if width < txHz/512 {
		return out
	}

	// A windowed sinc, tabulated by where between two samples it is asked.
	const phases, lobes = 256, 8
	half := int(math.Ceil(lobes * txHz / width))
	var table [phases][]complex128
	taps := func(phase int) []complex128 {
		if table[phase] != nil {
			return table[phase]
		}
		h := make([]complex128, 2*half+1)
		for k := range h {
			tau := (float64(phase)/phases - float64(k-half)) / txHz
			x := width * tau
			w := math.Cos(math.Pi * x / (2 * lobes))
			if math.Abs(x) >= lobes {
				w = 0
			}
			h[k] = cmplx.Rect(width/txHz*sinc(x)*w*w, 2*math.Pi*centre*tau)
		}
		table[phase] = h
		return h
	}
	for m := range out {
		at := float64(m) * txHz / rxHz
		first := int(math.Floor(at))
		phase := int((at-float64(first))*phases + 0.5)
		if phase == phases {
			first, phase = first+1, 0
		}
		h := taps(phase)
		from, to := max(first-half, 0), min(first+half, len(samples)-1)
		var sum complex128
		for i := from; i <= to; i++ {
			sum += samples[i] * h[i-first+half]
		}
		turns := math.Mod(offsetHz*float64(m)/rxHz, 1)
		out[m] = sum * cmplx.Rect(1, 2*math.Pi*turns)
	}
	return out
}

func sinc(x float64) float64 {
	if x == 0 {
		return 1
	}
	return math.Sin(math.Pi*x) / (math.Pi * x)
}

// SelectivityDB is how far an SX126x pushes down a signal whose nearest edge is
// gapHz outside a channel rxHz wide. The datasheet's adjacent channel and
// blocking figures all come to these, taken against the noise the receiver
// already has; between them is a straight line on a log scale.
func SelectivityDB(gapHz, rxHz float64) float64 {
	const atOneChannel = 55.0
	if gapHz <= 0 {
		return 0
	}
	if gapHz <= rxHz {
		return atOneChannel * gapHz / rxHz
	}
	fromHz, fromDB := rxHz, atOneChannel
	for _, p := range [...]struct{ hz, dB float64 }{{1e6, 71}, {2e6, 73}, {10e6, 82}} {
		if gapHz <= p.hz {
			return fromDB + (p.dB-fromDB)*math.Log(gapHz/fromHz)/math.Log(p.hz/fromHz)
		}
		fromHz, fromDB = p.hz, p.dB
	}
	return fromDB
}
