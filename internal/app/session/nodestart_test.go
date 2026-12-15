package session

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A node started while the firmware is starting is refused, not waited on:
// the start in flight holds the engine and asks the store, and node.start
// runs on the store, so waiting hung the session for good.
func TestNodeStartIsRefusedWhileFirmwareIsStarting(t *testing.T) {
	store := state.New(10)
	s := &Sim{}
	Register(store, s)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	go store.Run(ctx)
	if _, err := store.Do(ctx, "project.open", "../../../fixtures/fixture-fem-e22.json"); err != nil {
		t.Skip("no fixture:", err)
	}
	s.starting.Store(true)
	name := store.Snapshot().Nodes[0].Name
	_, err := store.Do(ctx, "node.start", map[string]any{"node": name})
	if err == nil || !strings.Contains(err.Error(), "while the firmware is starting") {
		t.Fatalf("node.start during a start: %v", err)
	}
}
