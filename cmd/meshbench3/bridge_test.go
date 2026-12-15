package main

import (
	"context"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	_ "github.com/MeshBench/meshbench/internal/app/session/domains"
)

// The view carries each node's firmware state once the mesh is up, which is
// what the inspector and the guided flows wait on.
func TestViewCarriesNodeState(t *testing.T) {
	if testing.Short() {
		t.Skip("starts real firmware")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st, sm := session.Boot(session.Options{Headless: true, NoPrefs: true})
	defer st.Close()
	defer sm.Close()
	go st.Run(ctx)
	if _, err := st.Do(ctx, "project.open", "fixture-fife-strict.json"); err != nil {
		t.Fatal(err)
	}
	if err := sm.PlayWhenReady(ctx, st, 0, 0); err != nil {
		t.Fatal(err)
	}
	b := NewBridge(ctx, st, sm)
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		v := b.View()
		running := 0
		for _, n := range v.Nodes {
			if n.State == "running" {
				running++
			}
		}
		if running > 0 {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	v := b.View()
	t.Fatalf("no node reported running; first node %+v, stats rows in snapshot: %d", v.Nodes[0], len(st.Snapshot().Stats))
}
