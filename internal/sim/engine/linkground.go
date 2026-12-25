package engine

import "math"

// Moves is how many times a node of this engine has been put somewhere else.
// A matrix read out of the engine belongs to the layout it was started for
// only while this has not changed.
func (e *Engine) Moves() int64 { return e.moves.Load() }

// ForgetMissingGround drops every pair that was refused because the ground
// under it had not been fetched, so the next warm walks it again. Tiles arrive
// after a network was first measured, and a refusal kept from before they did
// reads as two places that cannot hear each other.
//
// Two nodes on one spot are refused for good and stay in: dropping them would
// leave the matrix short of complete for as long as they stood there.
func (e *Engine) ForgetMissingGround() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for k, loss := range e.linkCache {
		if !math.IsInf(loss, 1) || k[1] >= len(e.nodes) {
			continue
		}
		if e.nodes[k[0]].specRef().Position == e.nodes[k[1]].specRef().Position {
			continue
		}
		delete(e.linkCache, k)
	}
	for k, p := range e.profCache {
		if p == nil {
			delete(e.profCache, k)
		}
	}
}
