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
	fb, bb := over(ctx, field, fsm), over(ctx, bench, bsm)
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
	boot := func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}
	field := NewField(ctx, boot, "off")
	defer field.Close()
	bb := NewBreadboard(ctx, field, boot)
	defer bb.Close()
	parts := []BoardNode{{Name: "Phone side", Kind: "c"}, {Name: "Middle", Kind: "r"}, {Name: "Far end", Kind: "c"}}
	wires := []BoardLink{{A: "Phone side", B: "Middle", Loss: 120}, {A: "Middle", B: "Far end", Loss: 125}}
	if r := bb.Sync(parts, wires); !r.OK {
		t.Fatal(r.Said)
	}
	l := bb.cur()
	if err := l.sm.PlayWhenReady(ctx, l.st, 0, 0); err != nil {
		t.Fatal(err)
	}
	wires[1].Loss = 140
	r := bb.Sync(parts, wires)
	if !r.OK || r.Said != "Breadboard: 3 parts, 1 links set" {
		t.Fatalf("second sync: %+v", r)
	}
	// Firmware comes up when it comes up: a loaded machine takes longer, so
	// the test waits for it rather than for a fixed time.
	var running, heard int
	var v View
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		v = bb.View()
		running, heard = 0, 0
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
		if running == 3 && heard == 2 {
			return
		}
	}
	t.Fatalf("running %d, links that close %d: %v", running, heard, v.Links)
}

// A bench closed and opened again is a new session: what the old one ran has
// stopped, the network opens into the new one, and a change marks it unsaved
// until it is opened afresh.
func TestFieldClosesAndOpensAgain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := NewField(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}, "off")
	defer b.Close()
	if r := b.Open("fixture-fife-strict.json"); !r.OK {
		t.Fatal(r.Said)
	}
	if r := b.Close(); !r.OK || !b.View().Closed {
		t.Fatalf("close: %+v", r)
	}
	if r := b.Do("nodes.list", nil); r.OK {
		t.Fatal("a closed bench answered a verb")
	}
	if r := b.Open("fixture-fife-strict.json"); !r.OK {
		t.Fatal(r.Said)
	}
	if v := b.View(); v.Closed || len(v.Nodes) != 58 || v.Dirty {
		t.Fatalf("reopened: closed %v, %d nodes, dirty %v", v.Closed, len(v.Nodes), v.Dirty)
	}
	if r := b.Do("nodes.move", map[string]string{"node": "Markinch", "lat": "56.21", "lon": "-3.14"}); !r.OK {
		t.Fatal(r.Said)
	}
	if v := b.View(); !v.Dirty || !v.StaleLinks || v.Name != "" {
		t.Fatalf("after a move: dirty %v, stale %v, name %q", v.Dirty, v.StaleLinks, v.Name)
	}
	if names := unsavedOf(b); len(names) != 1 || names[0] != "fife-strict" {
		t.Fatalf("unsaved: %v", names)
	}
}

// over is a bridge onto a session the test already runs and will close.
func over(ctx context.Context, st *state.Store, sm *session.Sim) *Bridge {
	b := &Bridge{ctx: ctx}
	b.catalogue(st)
	b.sess = &live{st: st, sm: sm, cancel: func() {}}
	return b
}
