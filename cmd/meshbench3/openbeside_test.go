package main

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// A network that fails to open beside the others leaves the one that was in
// front in front, not whichever was parked first.
func TestAFailedOpenBesideKeepsTheFrontNetwork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	boot := func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}
	b := NewField(ctx, boot, "off")
	defer b.closeAll()
	if r := b.New(); !r.OK {
		t.Fatal(r.Said)
	}
	if r := b.NewBeside(); !r.OK {
		t.Fatal(r.Said)
	}
	front := b.cur()
	if r := b.OpenBeside("/no/such/network.json"); r.OK {
		t.Fatal("a file that is not there opened")
	}
	if b.cur() != front {
		t.Error("a failed open brought another network to the front")
	}
	b.mu.Lock()
	n := len(b.parked)
	b.mu.Unlock()
	if n != 1 {
		t.Errorf("%d parked after a failed open, want the 1 there was", n)
	}
}
