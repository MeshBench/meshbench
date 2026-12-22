package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// A window that was killed took everything unsaved with it, and the next one
// said nothing about it.
func TestUnsavedWorkOutlivesAKilledWindow(t *testing.T) {
	home := t.TempDir()
	for _, v := range []string{"XDG_CONFIG_HOME", "APPDATA", "HOME"} {
		t.Setenv(v, home)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	window := func() (*Bridge, *Breadboard) {
		boot := func() (*state.Store, *session.Sim) {
			return session.Boot(session.Options{Headless: true, NoPrefs: true})
		}
		b := NewField(ctx, boot, "off")
		bb := NewBreadboard(ctx, b, boot)
		t.Cleanup(func() { bb.Close(); b.closeAll() })
		if r := b.New(); !r.OK {
			t.Fatal(r.Said)
		}
		b.recovery = newRecovery()
		return b, bb
	}
	b, bb := window()
	if got := b.Recovered(); got != (Recovered{}) {
		t.Fatalf("offered %+v on a first start", got)
	}
	b.catchUp()
	b.recovery.write(b, bb)
	if _, err := os.Stat(b.recovery.dir); err == nil {
		t.Error("a copy was kept of a network nobody has changed")
	}
	if r := b.Do("nodes.place", map[string]string{"name": "Hilltop", "lat": "56.0", "lon": "-3.0"}); !r.OK {
		t.Fatal(r.Said)
	}
	bb.KeepDrawing(`{"nodes":[{"name":"r1"}]}`)
	b.catchUp()
	b.recovery.write(b, bb)

	// Killed: its folder stays, under a process that is not there.
	root := filepath.Dir(b.recovery.dir)
	if err := os.Rename(b.recovery.dir, filepath.Join(root, "0")); err != nil {
		t.Fatal(err)
	}
	next, _ := window()
	was := next.Recovered()
	if was.Network == "" || was.Board == "" || was.When == "" {
		t.Fatalf("offered %+v", was)
	}
	if r := next.Recover(true); !r.OK {
		t.Fatal(r.Said)
	}
	if n := next.cur().st.Snapshot().Nodes; len(n) != 1 || n[0].Name != "Hilltop" {
		t.Errorf("brought back %+v", n)
	}
	if got := next.networkName(); got != was.Network {
		t.Errorf("%q came back as %q", was.Network, got)
	}
	next.catchUp()
	if !next.Dirty() {
		t.Error("what was brought back counts as saved")
	}
	if got := next.Recovered(); got != (Recovered{}) {
		t.Errorf("offered again: %+v", got)
	}
	next.recovery.close()
	if left, _ := os.ReadDir(root); len(left) != 0 {
		t.Errorf("%d folders left behind", len(left))
	}
}
