package engine

import "github.com/MeshBench/meshbench/internal/world/scenario"

// SetWiFiAccess changes whether a node's board may connect out over its
// Wi-Fi. Held here because the engine's copy of the spec is what the next
// start reads: the emulator's network is fixed when it starts, so the change
// reaches a running board only once it restarts.
func (e *Engine) SetWiFiAccess(name string, on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, nd := range e.nodes {
		if nd.specRef().Name == name {
			nd.changeSpec(func(s *scenario.Node) { s.WiFiAccess = on })
		}
	}
}
