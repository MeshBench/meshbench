package main

import (
	"context"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// A Breadboard is its own session beside the Field's, in the same process.
// Both must run firmware at once without either disturbing the other.
func TestTwoSessionsRunSideBySide(t *testing.T) {
	if testing.Short() {
		t.Skip("starts real firmware")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	field, fsm := session.Boot(session.Options{Headless: true, NoPrefs: true})
	defer field.Close()
	defer fsm.Close()
	go field.Run(ctx)
	if _, err := field.Do(ctx, "project.open", "fixture-fife-strict.json"); err != nil {
		t.Fatal(err)
	}
	bench, bsm := session.Boot(session.Options{Headless: true, NoPrefs: true})
	defer bench.Close()
	defer bsm.Close()
	go bench.Run(ctx)
	if _, err := bench.Do(ctx, "project.new", nil); err != nil {
		t.Fatal(err)
	}
	for i, n := range []string{"Bench A", "Bench B"} {
		if _, err := bench.Do(ctx, "nodes.place", map[string]any{"name": n, "lat": 0.0, "lon": float64(i) * 0.01, "kind": "companion"}); err != nil {
			t.Fatal(err)
		}
		if _, err := bench.Do(ctx, "node.set_firmware", map[string]any{"node": n, "version": "companion-v1.17.1"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := bench.Do(ctx, "link.pin", map[string]any{"a": "Bench A", "b": "Bench B", "loss_db": 110.0}); err != nil {
		t.Fatal(err)
	}
	if err := fsm.PlayWhenReady(ctx, field, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := bsm.PlayWhenReady(ctx, bench, 0, 0); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	fb, bb := NewBridge(ctx, field, fsm), NewBridge(ctx, bench, bsm)
	count := func(v View) (n int) {
		for _, x := range v.Nodes {
			if x.State == "running" {
				n++
			}
		}
		return n
	}
	if f, b := count(fb.View()), count(bb.View()); f < 50 || b != 2 {
		t.Fatalf("running: field %d, bench %d", f, b)
	}
	if v := bb.View(); len(v.Links) != 1 || v.Links[0][3] <= 0 {
		t.Fatalf("bench links %v", v.Links)
	}
}

// Sync places, builds and pins a board, and a second Sync after a slider
// moved sends only the pair that changed, leaving the firmware running.
func TestBreadboardSync(t *testing.T) {
	if testing.Short() {
		t.Skip("starts real firmware")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	bb := NewBreadboard(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	})
	defer bb.Close()
	parts := []BoardNode{{Name: "Phone side", Kind: "c"}, {Name: "Middle", Kind: "r"}, {Name: "Far end", Kind: "c"}}
	wires := []BoardLink{{A: "Phone side", B: "Middle", Loss: 120}, {A: "Middle", B: "Far end", Loss: 125}}
	if r := bb.Sync(parts, wires); !r.OK {
		t.Fatal(r.Said)
	}
	if err := bb.sm.PlayWhenReady(ctx, bb.st, 0, 0); err != nil {
		t.Fatal(err)
	}
	wires[1].Loss = 140
	r := bb.Sync(parts, wires)
	if !r.OK || r.Said != "Breadboard: 3 parts, 1 links set" {
		t.Fatalf("second sync: %+v", r)
	}
	time.Sleep(2 * time.Second)
	v := bb.View()
	running, heard := 0, 0
	for _, n := range v.Nodes {
		if n.State == "running" {
			running++
		}
	}
	for _, l := range v.Links {
		if l[3] > 0 {
			heard++
		}
	}
	if running != 3 || heard != 2 {
		t.Fatalf("running %d, links that close %d: %v", running, heard, v.Links)
	}
}
