package engine

import "context"

// KeepDown keeps a node's firmware down through every whole-mesh attach, or lets
// it start again. A node stopped by hand, or one whose battery has run flat,
// is down on purpose; the next press of play starting "every node that is not
// running" brought it straight back, so a flat relay went on relaying.
func (e *Engine) KeepDown(name string, on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !on {
		delete(e.keptDown, name)
		return
	}
	if e.keptDown == nil {
		e.keptDown = map[string]bool{}
	}
	e.keptDown[name] = true
}

// KeptDown is how many nodes are kept down, which is how many a start of
// every node leaves alone.
func (e *Engine) KeptDown() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.keptDown)
}

// IsKeptDown is whether one node is kept down.
func (e *Engine) IsKeptDown(name string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.keptDown[name]
}

// AttachOne starts one node's firmware and no other. Starting one node
// through the whole-mesh attach also started every other node that was down
// at that moment - in the middle of its own change of build, a reflash of two
// boards at once booted the second on the build it was leaving.
//
// It starts now, without the boot stagger: one node has no cold-start pile-up
// to spread, and a chip held in its ROM bootloader never acknowledges an
// offset, so a board reset waited on one for minutes.
func (e *Engine) AttachOne(ctx context.Context, seed uint64, name string) error {
	return e.attach(ctx, seed, nil, name)
}
