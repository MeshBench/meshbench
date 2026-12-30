package engine

import (
	"math"

	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// emitterView is what the interference sources come to at one receiver: the
// power of those that never stop, in dBm, and each of those that do.
type emitterView struct {
	steadyDBm float64
	bursts    []burstSource
}

// emitterNoiseAt is the extra noise power the sources that are always on
// deliver into one receiver's bandwidth, in dBm: -Inf when none reach.
//
// Per ADR-0012: continuous interferers do not fit the burst channel loop, so
// they are a raised floor per receiver, computed through the same path loss,
// diffraction and antenna gains as a mesh transmission.
func (e *Engine) emitterNoiseAt(rx int) float64 { return e.emittersAt(rx).steadyDBm }

// emittersAt is cached with the link cache: emitters move exactly as often as
// nodes do.
func (e *Engine) emittersAt(rx int) emitterView {
	e.mu.Lock()
	if v, ok := e.emitterNoise[rx]; ok {
		e.mu.Unlock()
		return v
	}
	nodes := make([]*Node, len(e.nodes))
	copy(nodes, e.nodes)
	e.mu.Unlock()

	view := emitterView{steadyDBm: math.Inf(-1)}
	rxPHY := e.phyAt(nodes[rx])
	for i, n := range nodes {
		if n.specRef().Kind != scenario.Emitter || i == rx {
			continue
		}
		loss, ok := e.pathLoss(i, rx)
		if !ok {
			continue
		}
		p := e.rxPowerDBm(nodes, i, rx, loss)
		// What lands in the channel, and what gets past the filters beside it.
		p -= lossIntoChannel(phy{freqMHz: n.specRef().Radio.CentreHz / 1e6,
			bandwidthHz: n.specRef().Radio.BandwidthHz}, rxPHY)
		if math.IsInf(p, -1) {
			continue
		}
		if duty := n.specRef().EmitterDutyPct; duty > 0 && duty < 100 {
			lasts := n.specRef().BurstMs()
			view.bursts = append(view.bursts, burstSource{node: i, name: n.specRef().Name,
				dBm: p, lastsMs: lasts, everyMs: lasts * 100 / duty})
			continue
		}
		view.steadyDBm = addDBm(view.steadyDBm, p)
	}
	e.mu.Lock()
	e.emitterNoise[rx] = view
	e.mu.Unlock()
	return view
}

// overlapFraction is how much of an emitter's power falls inside a receiver's
// passband, assuming the emitter's power is spread evenly over its bandwidth —
// flat-spectrum, which overstates a carrier's edges and understates its
// centre, and is the honest simple model.
func overlapFraction(emCentre, emBW, rxCentre, rxBW float64) float64 {
	if emBW <= 0 {
		emBW = 1
	}
	lo := math.Max(emCentre-emBW/2, rxCentre-rxBW/2)
	hi := math.Min(emCentre+emBW/2, rxCentre+rxBW/2)
	if hi <= lo {
		return 0
	}
	return (hi - lo) / emBW
}

// FloorAt reports a node's noise floor: thermal, and with the emitter fleet's
// contribution — the per-receiver figure the link budget shows. A source that
// is on part of the time counts by its average.
func (e *Engine) FloorAt(name string) (thermalDBm, withEmittersDBm float64, ok bool) {
	e.mu.Lock()
	idx := -1
	for i, n := range e.nodes {
		if n.specRef().Name == name {
			idx = i
			break
		}
	}
	e.mu.Unlock()
	if idx < 0 {
		return 0, 0, false
	}
	e.mu.Lock()
	spec, rxPHY := e.nodes[idx].Spec(), e.phyAt(e.nodes[idx])
	e.mu.Unlock()
	thermal := dsp.NoiseFloorDBm(rxPHY.bandwidthHz, e.noiseFigOf(&spec))
	view := e.emittersAt(idx)
	extra := view.steadyDBm
	for _, b := range view.bursts {
		extra = addDBm(extra, b.dBm+10*math.Log10(b.lastsMs/b.everyMs))
	}
	if math.IsInf(extra, -1) {
		return thermal, thermal, true
	}
	return thermal, addDBm(thermal, extra), true
}
