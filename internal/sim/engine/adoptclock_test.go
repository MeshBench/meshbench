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
	if !e.adopt(0, &firmware.Node{}, 0) {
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
