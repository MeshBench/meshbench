package engine

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A node started part-way through a run - a board restarted to change its
// Wi-Fi, say - is asked first for its own boot offset plus one step, not for
// the whole run so far; and a mark left by the process it replaces does not
// keep it from being ticked.
func TestANodeStartedMidRunCountsFromItsOwnStart(t *testing.T) {
	n := &Node{}
	n.state.Store(&nodeState{spec: scenario.Node{Name: "Obs"}})
	e := &Engine{nodes: []*Node{n}, firmwareAt: 900_000,
		firmwareDown: map[string]string{"Obs": "it exited"}}
	if !e.adopt(0, &firmware.Node{}, 0, scenario.FirmwareRef{}) {
		t.Fatal("not adopted")
	}
	got := e.firmwareTargets(900_050)
	if len(got) != 1 {
		t.Fatalf("the restarted node is not ticked: %v", got)
	}
	if got[0].atMs != 50 {
		t.Errorf("asked for %d ms on its first tick, want 50", got[0].atMs)
	}
}

// A build chosen while a board was still starting was recorded as the one it
// had started on, so nothing saw that the board was on the build before it.
func TestANodeIsRecordedOnTheBuildItStartedOn(t *testing.T) {
	n := &Node{}
	n.state.Store(&nodeState{spec: scenario.Node{Name: "R5", Firmware: scenario.FirmwareRef{Version: "chosen since"}}})
	e := &Engine{nodes: []*Node{n}, firmwareDown: map[string]string{}}
	e.adopt(0, &firmware.Node{}, 0, scenario.FirmwareRef{Version: "started on"})
	if with, up := e.StartedWith(n); !up || with.Version != "started on" {
		t.Errorf("recorded on %+v", with)
	}
}
