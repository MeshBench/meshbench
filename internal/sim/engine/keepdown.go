package engine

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
