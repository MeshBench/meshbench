// What a collision does to the symbols it lands on.
//
// Winning the demodulator is not the same as surviving it. A receiver locked
// onto a preamble goes on being hit by everything else that keys up during the
// rest of the packet, and the symbols underneath those hits are destroyed - so
// a packet can lock cleanly, be the strongest thing in the window on average,
// and still fail its CRC because something stamped on the middle of it.
//
// In waveform mode this needs no model at all: interferers are summed into the
// receiver's window as IQ and the demodulator finds out the hard way. The
// calculated path has no window, and without this it had no corruption either
// - an interferer was either loud enough to fail one ratio across the whole
// packet, or it may as well never have transmitted. Both are wrong in the same
// direction, which is the direction this simulator is already prone to.
//
// Still not a rule that overlapping packets fail. Whether the wanted signal
// rides over an interferer is the capture threshold's business; whether the
// damage that gets through is repairable is the interleaver's. Two packets can
// overlap completely and both be fine, which is what capture effect means.
package engine

import (
	"math"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/rf/dsp"
)

// span is a stretch of a transmission, in engine milliseconds.
type span struct{ from, to uint32 }

// hit is a stretch of a transmission under something that can keep its receiver
// from reading it: another frame's chirps, or a burst of noise.
type hit struct {
	span
	// overDB is how far past the limit a chirp is. Lying over part of a symbol
	// it loses 20 times the logarithm of that part, as its peak shrinks with it.
	overDB float64
	// noise is a burst's power and steady that of the noise under it, both in
	// multiples of what dsp.SymbolSNRdB allows. Zero for a chirp.
	noise, steady float64
}

// The symbols before the data, counted back from it: two upchirps of sync word
// and two and a quarter downchirps, and the preamble before those.
const (
	syncA      = -4
	syncB      = -3
	downchirp1 = -2
	downchirp2 = -1
)

// syncSymbols is the sync word and the start of frame between the preamble and
// the header.
const syncSymbols = 4.25

// damage is what hits destroyed of a transmission: how many symbols, how many
// of those in the header block, and whether the coding can put the header and
// the rest back together.
//
// The header is told apart because the chip answers differently for it: a
// header it cannot read raises HeaderErr and nothing more, where a payload it
// cannot read raises RxDone beside CrcErr. Which of the two a firmware is told
// decides which of its error paths runs.
type damage struct {
	symbols, header   float64
	fatal, headerLost bool
}

// repaired is how many symbols were lost and put back.
func (d damage) repaired() int {
	if d.fatal {
		return 0
	}
	return int(d.symbols)
}

// damageOf works symbol by symbol, in as much of the frame as its receiver
// needs. Two hits on one symbol destroy it once. rx picks what each destroyed
// symbol reads as, so that runs repeat.
func (e *Engine) damageOf(rx int, t transmission, hits []hit, p phy) damage {
	symbolMs := 1000 * math.Pow(2, float64(p.sf)) / p.bandwidthHz
	if len(hits) == 0 || symbolMs <= 0 {
		return damage{}
	}
	blank := float64(dsp.BlankSymbols(p.sf))
	dataMs, _ := headerBlockMs(t.startMs, p.preambleSymbols()+dsp.BlankSymbols(p.sf), symbolMs)
	needed := float64(neededFromMs(t, p))
	lost, noise, part := map[int]uint64{}, map[int]float64{}, map[int]float64{}
	pick := dsp.Philox{Seed: e.Config.Seed ^ t.packetID*0x9E3779B97F4A7C15}
	at := func(k int) uint64 { return uint64(rx)<<32 | uint64(uint32(k)) }
	steady := 0.0
	for _, h := range hits {
		from, to := max(float64(h.from), needed), float64(h.to)
		if h.noise > 0 {
			// Once locked on, a receiver loses nothing with a preamble symbol.
			// Another frame's chirps there can still take it.
			from, steady = max(from, dataMs-(blank+syncSymbols)*symbolMs), h.steady
		}
		for k := int(math.Floor((from-dataMs)/symbolMs - 1)); ; k++ {
			start := dataMs + float64(k)*symbolMs
			if k < 0 {
				start -= (blank + 0.25) * symbolMs
			}
			if start >= to {
				break
			}
			share := (min(to, start+symbolMs) - max(from, start)) / symbolMs
			switch {
			case share <= 0:
			case h.noise > 0:
				noise[k] += share * h.noise
				part[k] = min(1, part[k]+share)
			case h.overDB+20*math.Log10(share) >= 0:
				lost[k] = pick.BitsAt(at(k))
			}
		}
	}
	// What the steady noise costs by itself is counted for the whole frame.
	for k, n := range noise {
		loss := dsp.SymbolLoss
		if k == syncA || k == syncB {
			loss = dsp.SyncSymbolLoss
		}
		if pick.UniformAt(at(k)|1<<63) < loss(p.sf, steady+n, (steady+n*part[k])/(steady+n))-loss(p.sf, steady, 1) {
			lost[k] = pick.BitsAt(at(k))
		}
	}
	return damageFrom(lost, len(t.frame), p)
}

// uncapturedSpans is where co-channel traffic the receiver could not capture
// over lands on a transmission, one hit per interferer, unsorted.
func (e *Engine) uncapturedSpans(rx int, t transmission, wantedDBm float64,
	concurrent []transmission, nodes []*Node, txPHY phy) []hit {

	var hits []hit
	for _, other := range concurrent {
		if other.packetID == t.packetID || other.from == rx || other.from == t.from {
			continue
		}
		from, to := maxU32(other.startMs, t.startMs), minU32(other.endMs, t.endMs)
		if to <= from {
			continue
		}
		less, collides := asInterference(e.phyAt(nodes[other.from]), txPHY)
		if !collides {
			continue
		}
		loss, ok := e.pathLoss(other.from, rx)
		if !ok {
			continue
		}
		otherDBm := e.arrivesDBm(nodes, other, rx, loss) - less
		if wantedDBm-otherDBm >= captureThresholdDB {
			// Captured: the interferer is present, and irrelevant.
			continue
		}
		hits = append(hits, hit{span: span{from, to}, overDB: otherDBm + captureThresholdDB - wantedDBm})
	}
	return hits
}

// weakFailure is what the chip is told of a frame lost to interference it
// could not capture over. Interference that arrived while the preamble still
// had to be found left the receiver nothing to lock onto; arriving later, it
// found a receiver that had locked, and what it then destroyed decides between
// a header error and a CRC error.
func (e *Engine) weakFailure(rx int, t transmission, wantedDBm float64,
	concurrent []transmission, nodes []*Node, txPHY phy, d damage) firmware.FrameFailure {

	symbolMs := 1000 * math.Pow(2, float64(txPHY.sf)) / txPHY.bandwidthHz
	lockMs := float64(t.startMs) + float64(txPHY.preambleSymbols()-4)*symbolMs
	for _, h := range e.uncapturedSpans(rx, t, wantedDBm, concurrent, nodes, txPHY) {
		if float64(h.from) < lockMs {
			return firmware.FailedNoLock
		}
	}
	return txPHY.failureOf(!d.headerLost)
}

// headerBlockMs is where a transmission's explicit header sits on the air: the
// first interleaver block after the preamble, the two sync symbols and the
// 2.25-symbol start of frame, eight symbols long and always coded at CR 4/8.
func headerBlockMs(startMs uint32, preamble int, symbolMs float64) (from, to float64) {
	from = float64(startMs) + (float64(preamble)+syncSymbols)*symbolMs
	return from, from + 8*symbolMs
}

// failureOf is what the chip raises for a frame it locked onto and lost: a
// header it could not read is HeaderErr and nothing more; a header that read
// and a payload that did not is RxDone beside CrcErr, with the bytes the
// receive chain produced left in the buffer.
func (a phy) failureOf(headerOK bool) firmware.FrameFailure {
	if headerOK || a.framing.implicit {
		return a.payloadFailure()
	}
	return firmware.FailedHeader
}

// lockFailure is failureOf for a receiver that may never have locked at all,
// which the chip has to hear about too: it guessed at a header from how long
// the carrier lasted, and for a frame it never locked onto the guess was wrong.
func (a phy) lockFailure(synced, headerOK bool) firmware.FrameFailure {
	if !synced {
		return firmware.FailedNoLock
	}
	return a.failureOf(headerOK)
}

func minU32(a, b uint32) uint32 {
	if a < b {
		return a
	}
	return b
}

func maxU32(a, b uint32) uint32 {
	if a > b {
		return a
	}
	return b
}
