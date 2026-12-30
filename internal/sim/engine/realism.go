// The imperfections a kind simulator leaves out, made optional and honest.
//
// Every effect here defaults off, is switched in the RF Simulation section
// of Configuration, and is stamped into results with the rest of the run's
// physics. Waveform mode puts them in the samples. The calculated path takes
// echoes, fading, receiver loss and clipping as decibels; crystal error costs a
// real receiver nothing until it is too far off to hear.
package engine

import (
	"math"

	"github.com/MeshBench/meshbench/internal/rf/channel"
)

// Realism is the switch set, carried on Config.
type Realism struct {
	// OscillatorPPM is the worst-case crystal error, in parts per million.
	// Each node gets a deterministic offset in [-ppm, +ppm] derived from its
	// name, and what the channel carries is the difference between the
	// transmitter's and the receiver's - exactly as two real radios disagree.
	OscillatorPPM float64
	// MultipathEchoDB adds one delayed reflection per path, this many dB
	// below the direct ray. Zero is off. The echo's excess delay is
	// deterministic per pair, and its phase is what makes two arrivals
	// reinforce or cancel - fading, from geometry rather than a dice roll.
	MultipathEchoDB float64
	// FadingHz slowly rotates each echo's phase over simulated time, so the
	// cancellation pattern breathes the way a real marginal link does.
	FadingHz float64
	// ImplementationLossDB is the receiver's shortfall from theory - the
	// SX1262's datasheet floors already include roughly 2 dB of it. Applied
	// as extra receiver noise, which is what it physically is.
	ImplementationLossDB float64
	// SaturationDBm clips the receiver's front end: any sample stronger is
	// flattened, harmonics and all. Zero means no clipping is modelled.
	SaturationDBm float64
}

// oscOffsetPPM is one node's crystal error: deterministic in the name, so
// the same scenario always disagrees with itself in the same way.
func oscOffsetPPM(name string, worstPPM float64) float64 {
	if worstPPM == 0 {
		return 0
	}
	h := uint64(1469598103934665603)
	for _, b := range []byte(name) {
		h ^= uint64(b)
		h *= 1099511628211
	}
	// Uniform in [-1, 1) from the hash's top bits.
	u := float64(h>>11) / float64(1<<53)
	return (u*2 - 1) * worstPPM
}

// crystalOffsetHz is how far apart a transmitter and a receiver are because
// their crystals disagree.
func (e *Engine) crystalOffsetHz(txNode, rxNode *Node) float64 {
	ppm := e.Config.Realism.OscillatorPPM
	if ppm == 0 {
		return 0
	}
	dppm := oscOffsetPPM(txNode.specRef().Name, ppm) - oscOffsetPPM(rxNode.specRef().Name, ppm)
	return e.phyAt(txNode).freqMHz * dppm
}

// echo is the one reflection multipath adds for a pair: how far behind the
// direct ray it arrives, in seconds, and how far round, in turns.
//
// The extra path is deterministic in the pair, a few hundred metres to a couple
// of kilometres, and the same both ways, as a real path is. The phase is the
// carrier's over that distance, drifted by the fading rate.
func (e *Engine) echo(oneEnd, otherEnd string, freqMHz float64, atMs uint32) (delaySec, turns float64) {
	if otherEnd < oneEnd {
		oneEnd, otherEnd = otherEnd, oneEnd
	}
	h := uint64(14695981039346656037)
	for _, b := range []byte(oneEnd + "\x00" + otherEnd) {
		h ^= uint64(b)
		h *= 1099511628211
	}
	delaySec = (200 + float64(h%1800)) / 299792458.0
	turns = delaySec*freqMHz*1e6 + e.Config.Realism.FadingHz*float64(atMs)/1000 + float64(h%997)/997
	return delaySec, turns
}

// echoFor is a pair's echo as a transmission of its own, or nothing.
func (e *Engine) echoFor(direct channel.Transmission, txName, rxName string,
	txPHY phy, atMs uint32) (channel.Transmission, bool) {
	echoDB := e.Config.Realism.MultipathEchoDB
	if echoDB <= 0 {
		return channel.Transmission{}, false
	}
	delaySec, turns := e.echo(txName, rxName, txPHY.freqMHz, atMs)
	whole, part := math.Modf(direct.DelaySamples)
	echo := direct
	echo.GainDB = direct.GainDB - echoDB
	// channel.Observe turns a transmission by the fraction of its delay.
	_, frac := math.Modf(part + turns)
	echo.DelaySamples = whole + math.Floor(delaySec*txPHY.bandwidthHz) + frac
	return echo, true
}

// echoGainDB is what a pair's echo does to the power that arrives: up to 6 dB
// more where the two add, and a fade where they cancel. An echo a whole sample
// late falls in another bin of the receiver's and does neither.
func (e *Engine) echoGainDB(from, to *Node, on phy, atMs uint32) float64 {
	echoDB := e.Config.Realism.MultipathEchoDB
	if echoDB <= 0 {
		return 0
	}
	delaySec, turns := e.echo(from.specRef().Name, to.specRef().Name, on.freqMHz, atMs)
	if delaySec*on.bandwidthHz >= 1 {
		return 0
	}
	s, c := math.Sincos(2 * math.Pi * turns)
	level := math.Pow(10, -echoDB/20)
	return 20 * math.Log10(max(math.Hypot(1+level*c, level*s), 1e-3))
}

// arrivesDBm is the power of a transmission at a receiver, its echo included,
// for the judgements that work in decibels.
func (e *Engine) arrivesDBm(nodes []*Node, t transmission, to int, lossDB float64) float64 {
	return e.rxPowerDBm(nodes, t.from, to, lossDB) +
		e.echoGainDB(nodes[t.from], nodes[to], e.phyAt(nodes[t.from]), t.startMs)
}

// applyImplementationLoss raises a noise floor by the configured shortfall.
func (e *Engine) applyImplementationLoss(noiseDBm float64) float64 {
	return noiseDBm + e.Config.Realism.ImplementationLossDB
}

// saturate clips a window at the configured front-end ceiling, in place.
func (e *Engine) saturate(iq []complex128) {
	satDBm := e.Config.Realism.SaturationDBm
	if satDBm == 0 {
		return
	}
	limit := math.Pow(10, satDBm/20)
	for i, v := range iq {
		mag := math.Hypot(real(v), imag(v))
		if mag > limit {
			scale := limit / mag
			iq[i] = complex(real(v)*scale, imag(v)*scale)
		}
	}
}

// clippedByDB is how much more a signal spoils a weaker one on other settings
// when it is loud enough to clip the receiver, for the calculated path. Measured
// on saturate: it starts 1.8 dB below the ceiling and stops at 6.4 dB. A signal
// alone loses nothing, because a chirp's level never changes.
func (e *Engine) clippedByDB(dBm float64) float64 {
	ceiling := e.Config.Realism.SaturationDBm
	if ceiling == 0 {
		return 0
	}
	return min(max(2.4+1.3*(dBm-ceiling), 0), 6.4)
}

// SetRealism switches the imperfections live, on the same
// whole-transmission boundary the mode switch uses.
func (e *Engine) SetRealism(r Realism) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Config.Realism = r
}
