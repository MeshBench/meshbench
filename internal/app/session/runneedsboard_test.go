package session

import (
	"slices"
	"testing"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A board nobody had checked was refused with advice that led nowhere: the
// probe it named never lifted the refusal, and the view it named had gone.
// The run now asks, with the verb that says yes.
func TestAnUncheckedBoardIsOfferedRatherThanRefused(t *testing.T) {
	// Every board wired today has been checked, so one is unchecked for this.
	const name = "Heltec_v3"
	was := hw.EmulationVerified
	t.Cleanup(func() { hw.EmulationVerified = was })
	hw.EmulationVerified = slices.DeleteFunc(slices.Clone(was), func(b string) bool { return b == name })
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
