package emulated

import "github.com/MeshBench/meshbench/internal/firmware"

// Crash is what this board's console has said about crashing since it
// started.
func (e *EmulatedNode) Crash() firmware.Crash {
	if e.console == nil {
		return firmware.Crash{}
	}
	return e.console.Crash()
}
