package emulated

import "github.com/MeshBench/meshbench/internal/firmware"

// Crash is what this board has said about crashing since it started, on its
// console or, for a fault it prints nothing about, in its emulator's log.
func (e *EmulatedNode) Crash() firmware.Crash {
	if e.console != nil {
		if c := e.console.Crash(); c.Count > 0 {
			return c
		}
	}
	return e.busFault()
}
