// Frames as their carriers begin, for a node whose chip lands them as they
// arrive.
//
// A frame is delivered when it ends, and a firmware that reads its radio late
// on hardware finds the next frame's header, and then its bytes, behind the
// last one in the chip's buffer. A chip told only at the end cannot show that,
// so the engine says when each frame starts as well.
package engine

// framesStarting is, for every node, the transmissions that began in
// [since, now] loudly enough to be detected there, each told once.
func (e *Engine) framesStarting(since, now uint32) [][]transmission {
	e.mu.Lock()
	nodes := make([]*Node, len(e.nodes))
	copy(nodes, e.nodes)
	starting := e.newStartsLocked(since, now)
	e.mu.Unlock()

	out := make([][]transmission, len(nodes))
	for _, t := range starting {
		for i, dst := range nodes {
			if dst.Firmware != nil && e.detects(nodes, t, i) {
				out[i] = append(out[i], t)
			}
		}
	}
	return out
}

// newStartsLocked is what began in [since, now] and has not been announced.
// Since is included because a step collects what the firmware sent after
// running it, so a frame started at the last step's instant is first seen
// now. But a frame the engine itself put on the air at that instant was in
// flight at the last step too, and a chip told twice lands it twice, so each
// is remembered until it has left the air. Called with e.mu held.
func (e *Engine) newStartsLocked(since, now uint32) []transmission {
	var starting []transmission
	live := make(map[uint64]bool, len(e.inFlight))
	for _, t := range e.inFlight {
		live[t.packetID] = true
		if t.startMs < since || t.startMs > now || e.announced[t.packetID] {
			continue
		}
		if e.announced == nil {
			e.announced = map[uint64]bool{}
		}
		e.announced[t.packetID] = true
		starting = append(starting, t)
	}
	for id := range e.announced {
		if !live[id] {
			delete(e.announced, id)
		}
	}
	return starting
}
