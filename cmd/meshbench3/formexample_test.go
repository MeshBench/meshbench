package main

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// Aim antenna came up as node.aim at=Dunfermline: the manual's example, a
// node this network has not got, and Run refused it.
func TestANodeFieldIsNotFilledWithANodeFromTheManual(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := NewField(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}, "off")
	defer b.closeAll()
	if r := b.New(); !r.OK {
		t.Fatal(r.Said)
	}
	for _, f := range b.Form("node.aim", Context{Selected: []string{}}) {
		if f.Name == "at" && f.Value != "" {
			t.Errorf("at filled with %q from %s", f.Value, f.Source)
		}
	}
}
