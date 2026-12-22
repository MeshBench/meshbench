package session

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Twenty thousand nodes started two hundred million measurements that nothing
// could stop, and every run waited behind them.
func TestMeasuringTheLinksCanBeStopped(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	st, sm := Boot(Options{NoPrefs: true, Headless: true})
	defer sm.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.Run(ctx)
	var nodes []scenario.Node
	for i := range 3000 {
		nodes = append(nodes, scenario.Node{Name: fmt.Sprintf("n%d", i), Kind: scenario.SimpleRepeater,
			HeightAGLm: 5, TxPowerDBm: 22, Position: scenario.LatLon{Lat: 56 + float64(i%60)/50, Lon: -4 + float64(i/60)/25}})
	}
	st.HandleInternal("test.fill", func(w *state.World, _ any) (any, error) {
		sm.buildSeeded(nodes, 869.618, 1)
		w.Nodes = stateNodes(nodes)
		sm.warm(st, len(nodes))
		return nil, nil
	})
	ask(t, st, ctx, "terrain.allow", map[string]any{"on": false})
	ask(t, st, ctx, "test.fill", nil)
	job := func() (state.Job, bool) {
		for _, j := range st.Snapshot().Jobs {
			if j.ID == "links" {
				return j, true
			}
		}
		return state.Job{}, false
	}
	wait := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(20 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal("never " + what)
			}
		}
	}
	wait("started", func() bool { _, ok := job(); return ok })
	wait("said how long it would be", func() bool {
		for _, w := range st.Snapshot().Warnings {
			if strings.Contains(w.Text, "3000 nodes") {
				return true
			}
		}
		return false
	})
	ask(t, st, ctx, "job.cancel", map[string]any{"id": "links"})
	wait("stopped", func() bool { j, ok := job(); return ok && j.Finished })
	if j, _ := job(); !strings.Contains(j.What, "stopped") {
		t.Errorf("the job ended as %q", j.What)
	}
	if sm.warming() {
		t.Error("a run would still wait for the measurement that was stopped")
	}
}
