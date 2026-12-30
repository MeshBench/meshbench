// What a transmission does to a receiver it was not meant for: on another
// frequency, another bandwidth or another spreading factor. It is never
// received, and it is still power in the receiver.
package engine

import (
	"math"

	"github.com/MeshBench/meshbench/internal/rf/channel"
	"github.com/MeshBench/meshbench/internal/rf/dsp"
)

// sameTuning reports whether two radios sample the same piece of spectrum,
// whatever they say in it.
func (a phy) sameTuning(b phy) bool {
	return math.Abs(a.freqMHz-b.freqMHz) < sameFreqMHz && sameBandwidth(a.bandwidthHz, b.bandwidthHz)
}

// intoChannel is how much weaker a transmission sent with tx is once a receiver
// on rx has filtered it: what lands in the channel, and what leaks past the
// filters from beside it. Both are decibels lost, +Inf for nothing.
func intoChannel(tx, rx phy) (landed, leaked float64) {
	if tx.sameTuning(rx) {
		return 0, math.Inf(1)
	}
	txHz, rxHz := tx.freqMHz*1e6, rx.freqMHz*1e6
	in := overlapFraction(txHz, tx.bandwidthHz, rxHz, rx.bandwidthHz)
	landed, leaked = math.Inf(1), math.Inf(1)
	if in > 0 {
		landed = -10 * math.Log10(in)
	}
	if in < 1 {
		// Each side of the channel, from the nearest edge of what is there.
		off := math.Abs(txHz - rxHz)
		gap := max(off-tx.bandwidthHz/2-rx.bandwidthHz/2, rx.bandwidthHz/2)
		leaked = dsp.SelectivityDB(gap, rx.bandwidthHz) - 10*math.Log10(1-in)
	}
	return landed, leaked
}

// modKey is one transmission as one tuning samples it. The zero tuning is the
// sender's own.
type modKey struct {
	packetID         uint64
	offsetHz, rateHz float64
	leak             bool
}

// tunedSamples is a transmission's baseband at the rate and centre of on.
func (e *Engine) tunedSamples(c modCache, t transmission, tx, on phy) []complex128 {
	if tx.sameTuning(on) {
		return e.modulated(c, t, tx)
	}
	k := modKey{packetID: t.packetID, offsetHz: (tx.freqMHz - on.freqMHz) * 1e6, rateHz: on.bandwidthHz}
	if s, ok := c[k]; ok {
		return s
	}
	s := dsp.Retune(e.modulated(c, t, tx), tx.bandwidthHz, k.offsetHz, on.bandwidthHz)
	c[k] = s
	return s
}

// leakSamples is what gets past the receiver's filters from outside its
// channel: noise, for as long as the transmission lasts.
func (e *Engine) leakSamples(c modCache, t transmission, tx, on phy) []complex128 {
	k := modKey{packetID: t.packetID, rateHz: on.bandwidthHz, leak: true}
	if s, ok := c[k]; ok {
		return s
	}
	s := make([]complex128, int(float64(len(e.modulated(c, t, tx)))*on.bandwidthHz/tx.bandwidthHz))
	dsp.Philox{Seed: e.Config.Seed}.AddAWGN(s, 1, t.packetID*0xC2B2AE3D27D4EB4F)
	c[k] = s
	return s
}

// fillCache renders everything on air as on samples it, before listeners that
// only read the cache run in parallel.
func (e *Engine) fillCache(c modCache, air []transmission, nodes []*Node, on phy) {
	for _, t := range air {
		tx := e.phyAt(nodes[t.from])
		landed, leaked := intoChannel(tx, on)
		if !math.IsInf(landed, 1) {
			e.tunedSamples(c, t, tx, on)
		}
		if !math.IsInf(leaked, 1) {
			e.leakSamples(c, t, tx, on)
		}
	}
}

// leakTransmission is the leaked part of a transmission as one receiver gets
// it, or false if the receiver's own noise covers it.
func (e *Engine) leakTransmission(t transmission, rxIdx int, anchorMs float64,
	nodes []*Node, on phy, cache modCache) (channel.Transmission, bool) {
	src, tx := nodes[t.from], e.phyAt(nodes[t.from])
	_, leaked := intoChannel(tx, on)
	loss, ok := e.pathLoss(t.from, rxIdx)
	if !ok || math.IsInf(leaked, 1) {
		return channel.Transmission{}, false
	}
	dBm := e.rxPowerDBm(nodes, t.from, rxIdx, loss) - leaked
	if dBm < dsp.NoiseFloorDBm(on.bandwidthHz, e.noiseFigOf(nodes[rxIdx].specRef()))-15 {
		return channel.Transmission{}, false
	}
	return channel.Transmission{
		Node: src.specRef().Name, Samples: e.leakSamples(cache, t, tx, on), GainDB: dBm,
		StartSample: int(math.Floor((float64(t.startMs) - anchorMs) * on.bandwidthHz / 1000)),
	}, true
}

// lossIntoChannel is intoChannel's two parts taken together.
func lossIntoChannel(tx, rx phy) float64 {
	landed, leaked := intoChannel(tx, rx)
	return -addDBm(-landed, -leaked)
}

// asInterference is what a transmission counts as against a frame sent with rx,
// in the calculated path: how many decibels less than it arrived with, and
// whether it collides like another frame on the channel or only adds noise.
//
// Two chirps that sweep at the same rate stay on top of each other, so they
// collide. At different rates each smears the other into noise, the more so
// the more they differ; that part was measured in waveform mode.
func asInterference(tx, rx phy) (lossDB float64, collides bool) {
	if tx.sameChannel(rx) {
		return 0, true
	}
	apart := math.Abs(math.Log2(tx.sweepRate() / rx.sweepRate()))
	if apart < 0.5 && tx.invertIQ == rx.invertIQ {
		if landed, _ := intoChannel(tx, rx); landed < 10 {
			return landed, true
		}
	}
	return lossIntoChannel(tx, rx) + min(1.1*apart, 4), false
}

// sweepRate is how fast this radio's chirps move, in hertz per second.
func (a phy) sweepRate() float64 {
	return a.bandwidthHz * a.bandwidthHz / math.Pow(2, float64(a.sf))
}

// neededFromMs is when a frame starts to matter to its receiver, which finds it
// by the end of a long preamble and can lose the start of it for nothing.
func neededFromMs(t transmission, p phy) uint32 {
	symbolMs := 1000 * math.Pow(2, float64(p.sf)) / p.bandwidthHz
	return t.startMs + uint32(float64(max(p.preambleSymbols()-8, 0))*symbolMs)
}

// spoils reports whether a hit over that stretch of a frame is more than its
// coding can repair.
func spoils(t transmission, hit span, p phy) bool {
	symbolMs := 1000 * math.Pow(2, float64(p.sf)) / p.bandwidthHz
	lostMs := float64(hit.to) - float64(max(hit.from, neededFromMs(t, p)))
	_, survives := survivesCorruption(lostMs/symbolMs, p.codingRate)
	return !survives
}
