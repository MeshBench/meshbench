package session

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A reset takes the firmware down with the old engine. The rows kept saying
// every node was running, and whatever needs them stopped was refused.
func TestAResetLeavesNothingSaidToBeRunning(t *testing.T) {
	st := state.New(10)
	s := &Sim{gpuAsked: true}
	Register(st, s)
	st.Handle("test.up", func(w *state.World, _ any) (any, error) {
		w.Stats = []state.NodeStat{{Name: "Alpha", Running: true, State: "running"}}
		return nil, nil
	})
	st.Handle("test.up?", func(w *state.World, _ any) (any, error) { return w.Stats, nil })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.Run(ctx)

	s.build([]scenario.Node{repeaterNode("Alpha")}, 869.618)
	for _, v := range []string{"test.up", "sim.reset"} {
		if _, err := st.Do(ctx, v, nil); err != nil {
			t.Fatalf("%s: %v", v, err)
		}
	}
	got, _ := st.Do(ctx, "test.up?", nil)
	for _, r := range got.([]state.NodeStat) {
		if r.Running || r.State == "running" {
			t.Errorf("%s is still said to be running", r.Name)
		}
	}
}
