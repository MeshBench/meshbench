package main

import (
	"context"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// A second network opens beside the first rather than over it: the first
// keeps its nodes and its unsaved change behind a tab, comes back to the
// front with both, and closing the front brings the other forward.
func TestFieldsOpenBesideEachOther(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := NewField(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}, "off")
	defer b.closeAll()
	if r := b.Open("fixture-fife-strict.json"); !r.OK {
		t.Fatal(r.Said)
	}
	if r := b.Do("nodes.move", map[string]string{"node": "Markinch", "lat": "56.21", "lon": "-3.14"}); !r.OK {
		t.Fatal(r.Said)
	}
	_ = b.View()
	if r := b.NewBeside(); !r.OK {
		t.Fatal(r.Said)
	}
	v := b.View()
	if len(v.Nodes) != 0 || v.Dirty || len(v.Others) != 1 || v.Others[0].Nodes != 58 || !v.Others[0].Dirty {
		t.Fatalf("beside: %d nodes, dirty %v, others %+v", len(v.Nodes), v.Dirty, v.Others)
	}
	if names := unsavedOf(b); len(names) != 1 || names[0] != "fife-strict" {
		t.Fatalf("unsaved with one behind: %v", names)
	}
	behind := v.Others[0].Order
	if r := b.AskField(behind, "firmware.set", map[string]any{"nodes": []any{"Markinch"}, "version": "v9.9.9"}); !r.OK {
		t.Fatalf("changing a build on the network behind: %s", r.Said)
	}
	if v := b.View(); len(v.Nodes) != 0 || len(v.Others) != 1 {
		t.Fatalf("asking the network behind brought it forward: %d nodes, others %+v", len(v.Nodes), v.Others)
	}
	if r := b.AskField(behind+99, "firmware.fleet", nil); r.OK {
		t.Fatal("a network that is not open answered")
	}
	if r := b.SwitchField(0); !r.OK {
		t.Fatal(r.Said)
	}
	if v := b.View(); len(v.Nodes) != 58 || !v.Dirty || len(v.Others) != 1 || v.Others[0].Nodes != 0 {
		t.Fatalf("switched back: %d nodes, dirty %v, others %+v", len(v.Nodes), v.Dirty, v.Others)
	}
	// The build is put on in the background.
	runs := ""
	for end := time.Now().Add(5 * time.Second); runs != "v9.9.9" && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		for _, n := range b.View().Nodes {
			if n.Name == "Markinch" {
				runs = n.Version
			}
		}
	}
	if runs != "v9.9.9" {
		t.Fatalf("Markinch runs %q, want the build it was given while behind", runs)
	}
	b.closeFront()
	if v := b.View(); v.Closed || len(v.Nodes) != 0 || len(v.Others) != 0 {
		t.Fatalf("after closing the front: closed %v, %d nodes, others %d", v.Closed, len(v.Nodes), len(v.Others))
	}
	for i := 0; i < maxFields-1; i++ {
		if r := b.NewBeside(); !r.OK {
			t.Fatalf("network %d: %s", i+2, r.Said)
		}
	}
	if r := b.NewBeside(); r.OK {
		t.Fatalf("a network past %d opened", maxFields)
	}
}
