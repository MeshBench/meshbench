package session

import (
	"testing"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A board nobody had checked was refused with advice that led nowhere: the
// probe it named never lifted the refusal, and the view it named had gone.
// The run now asks, with the verb that says yes.
func TestAnUncheckedBoardIsOfferedRatherThanRefused(t *testing.T) {
	name := ""
	for _, b := range hw.Boards() {
		if (b.QEMU != nil || b.Renode != nil) && !hw.EmulationSupported(b.Name) {
			name = b.Name
			break
		}
	}
	if name == "" {
		t.Skip("every board with wiring has been checked")
	}
	s := &Sim{nodes: []scenario.Node{{Name: "a", Kind: scenario.SimpleRepeater,
		Firmware: scenario.FirmwareRef{Board: name, Version: "v1.17.1"}}}}
	asked := func() bool {
		for _, n := range s.runNeeds() {
			if n.Kind == "permission" && n.Name == name && n.Verb == "sim.unverified_wiring" {
				return true
			}
		}
		return false
	}
	if !asked() {
		t.Errorf("a run with a %s did not ask whether to run it unchecked", name)
	}
	s.unverifiedWiring = true
	if asked() {
		t.Error("it asked again after being told yes")
	}
}
