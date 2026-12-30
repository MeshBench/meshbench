package engine

import (
	"math"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// The chip programs frequency and bandwidth in steps, so what it reports is
// near what was asked for rather than equal to it.
const (
	sameFreqMHz       = 0.001
	sameBandwidthFrac = 0.01
)

func sameBandwidth(a, b float64) bool {
	return math.Abs(a-b) <= sameBandwidthFrac*math.Max(a, b)
}

// preambleSymbols is the preamble this radio sends: the chip's own once it has
// reported one, MeshCore's for the spreading factor until then.
func (a phy) preambleSymbols() int {
	if a.preamble > 0 {
		return a.preamble
	}
	return dsp.PreambleSymbols(a.sf)
}

// airtimeMs is how long this radio holds the air for a frame of n bytes.
func (a phy) airtimeMs(n int) float64 {
	return dsp.AirtimeAtRateMillis(a.sf, a.bandwidthHz, a.codingRate, a.preambleSymbols(), n,
		!a.framing.noCRC, !a.framing.implicit, a.lowDataRate())
}

// phyAt is the modem a node is really using: what its firmware programmed into
// the chip, or the network's settings while the chip has not reported.
func (e *Engine) phyAt(n *Node) phy {
	st := n.state.Load()
	if st.modem != nil {
		return *st.modem
	}
	return e.phyOf(&st.spec)
}

// reportedModem reads the chip's report against the settings planned for the
// node. A figure within a chip's step of the plan is the plan's own, so
// rounding in the chip does not move a link. It is false for a chip that has
// not been given a modulation yet.
func reportedModem(plan phy, st firmware.RadioStats) (phy, bool) {
	if !st.Configured || st.SF < 5 || st.SF > 12 || st.BandwidthHz == 0 || st.FreqHz == 0 {
		return phy{}, false
	}
	p := phy{
		freqMHz: float64(st.FreqHz) / 1e6, bandwidthHz: float64(st.BandwidthHz),
		sf: int(st.SF), codingRate: plan.codingRate, preamble: int(st.PreambleSyms),
		syncWord: st.SyncWord, invertIQ: st.InvertIQ,
		framing: reportedFraming(st.Framing, int(st.SF), float64(st.BandwidthHz)),
	}
	// The chip gives the denominator, 5 to 8; the engine counts 1 to 4.
	if st.CR >= 5 && st.CR <= 8 {
		p.codingRate = int(st.CR) - 4
	}
	if math.Abs(p.freqMHz-plan.freqMHz) < sameFreqMHz {
		p.freqMHz = plan.freqMHz
	}
	if sameBandwidth(p.bandwidthHz, plan.bandwidthHz) {
		p.bandwidthHz = plan.bandwidthHz
	}
	return p, true
}

// applyModem takes up the modem a node's chip reports. The caller holds e.mu.
func (e *Engine) applyModem(i int, st firmware.RadioStats) {
	n := e.nodes[i]
	was := e.phyAt(n)
	now, ok := reportedModem(e.phyOf(n.specRef()), st)
	if !ok || now == was {
		return
	}
	next := *n.state.Load()
	next.modem = &now
	n.state.Store(&next)
	delete(e.emitterNoise, i)
}

// ChipRadio is the modem settings a node's chip last reported, false until it
// has. The coding rate counts 1 to 4, as the network's does.
func (e *Engine) ChipRadio(n *Node) (scenario.RadioConfig, bool) {
	m := n.state.Load().modem
	if m == nil {
		return scenario.RadioConfig{}, false
	}
	return scenario.RadioConfig{
		CentreHz: m.freqMHz * 1e6, BandwidthHz: m.bandwidthHz,
		SpreadFactor: m.sf, CodingRate: m.codingRate,
	}, true
}

// forgetModem goes back to the network's settings, for a node whose next
// firmware has not said anything yet. The caller holds e.mu.
func (e *Engine) forgetModem(n *Node) {
	next := *n.state.Load()
	next.modem = nil
	n.state.Store(&next)
}

// offPlanLossDB is the extra free-space loss of sending on another frequency
// than the one the paths were measured at.
func (e *Engine) offPlanLossDB(n *Node) float64 {
	st := n.state.Load()
	if st.modem == nil {
		return 0
	}
	plan := e.phyOf(&st.spec).freqMHz
	if plan <= 0 || st.modem.freqMHz == plan {
		return 0
	}
	return 20 * math.Log10(st.modem.freqMHz/plan)
}
