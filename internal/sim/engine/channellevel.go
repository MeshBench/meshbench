package engine

import "math"

// channelLevels is the power in each target's channel now, in dBm: its own
// noise, the interference sources around it, and everything on the air, on
// whatever settings. It is what the chip's instantaneous RSSI reads.
func (e *Engine) channelLevels(now uint32, targets []ticked) map[int]float64 {
	e.mu.Lock()
	nodes := append([]*Node(nil), e.nodes...)
	var air []transmission
	for _, t := range e.inFlight {
		if now >= t.startMs && now < t.endMs {
			air = append(air, t)
		}
	}
	e.mu.Unlock()
	levels := make(map[int]float64, len(targets))
	for _, t := range targets {
		levels[t.i] = e.channelLevel(t.i, nodes, air)
		for _, b := range e.burstsAt(t.i, now, now+1) {
			levels[t.i] = addDBm(levels[t.i], b.dBm)
		}
	}
	return levels
}

func (e *Engine) channelLevel(i int, nodes []*Node, air []transmission) float64 {
	on := e.phyAt(nodes[i])
	level := e.noiseAt(i, nodes[i], on.bandwidthHz)
	for _, t := range air {
		if t.from == i {
			continue
		}
		into := lossIntoChannel(e.phyAt(nodes[t.from]), on)
		if math.IsInf(into, 1) {
			continue
		}
		if loss, ok := e.pathLoss(t.from, i); ok {
			level = addDBm(level, e.arrivesDBm(nodes, t, i, loss)-into)
		}
	}
	return level
}

// quietLevel is channelLevel with nothing on the air.
func (e *Engine) quietLevel(i int) float64 {
	e.mu.Lock()
	nodes := append([]*Node(nil), e.nodes...)
	e.mu.Unlock()
	return e.channelLevel(i, nodes, nil)
}

// ChannelLevelForTest is channelLevels for one node, with no firmware in it.
func (e *Engine) ChannelLevelForTest(now uint32, i int) float64 {
	return e.channelLevels(now, []ticked{{i: i}})[i]
}
