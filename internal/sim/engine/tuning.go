package engine

import (
	"math"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// offsetHz is how far off a receiver's frequency a sender arrives: what the two
// were set to, and how far their crystals disagree.
func (e *Engine) offsetHz(tx, rx *Node) float64 {
	return (e.phyAt(tx).freqMHz-e.phyAt(rx).freqMHz)*1e6 + e.crystalOffsetHz(tx, rx)
}

// toleratedHz is the most a sender can be off a receiver's frequency and lose
// nothing, from the SX1262 datasheet's receive table: a quarter of the
// bandwidth, and at the slowest spreading factors a limit in parts per million.
func (a phy) toleratedHz() float64 {
	most := a.bandwidthHz / 4
	if a.sf >= 10 {
		ppm := 200 / math.Pow(2, float64(a.sf-10))
		most = min(most, ppm*a.freqMHz)
	}
	return most
}

// hears reports whether a radio can receive what another sends, whatever the
// distance. Spreading factor, bandwidth and IQ must match, and the frequency be
// near enough. Coding rate is in the header, so it need not.
func (e *Engine) hears(rx, tx *Node) bool {
	a, b := e.phyAt(tx), e.phyAt(rx)
	return a.sf == b.sf && a.invertIQ == b.invertIQ && sameBandwidth(a.bandwidthHz, b.bandwidthHz) &&
		math.Abs(e.offsetHz(tx, rx)) <= b.toleratedHz()
}

// listensOn is a receiver's own settings, or the sender's for an SDR observer,
// which follows whatever is on the air.
func (e *Engine) listensOn(rx *Node, tx phy) phy {
	if rx.specRef().Kind == scenario.SDRObserver {
		return tx
	}
	return e.phyAt(rx)
}

// at is this radio's settings moved to another frequency.
func (a phy) at(freqMHz float64) phy {
	a.freqMHz = freqMHz
	return a
}
