package main

import (
	"context"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

func testBoard(t *testing.T) (*Breadboard, context.Context) {
	t.Helper()
	bb, _, ctx := testBoards(t)
	return bb, ctx
}

// testBoards is the Breadboard and the map's side of the window.
func testBoards(t *testing.T) (*Breadboard, *Bridge, context.Context) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	boot := func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}
	field := NewField(ctx, boot, "off")
	t.Cleanup(func() { field.Close() })
	bb := NewBreadboard(ctx, field, boot)
	t.Cleanup(func() { bb.Close() })
	return bb, field, ctx
}

// A part whose build is not on this computer waits for it by itself: put on a
// playing bench, it does not stop the clock under the parts already running.
func TestAPartWithNoBuildHereLeavesTheRestRunning(t *testing.T) {
	if testing.Short() {
		t.Skip("starts real firmware")
	}
	bb, ctx := testBoard(t)
	parts := []BoardNode{{Name: "A", Kind: "c"}, {Name: "B", Kind: "r", Build: "repeater-v0.0.0"}}
	if r := bb.Sync(parts[:1], nil); !r.OK {
		t.Fatal(r.Said)
	}
	l := bb.cur()
	if err := l.sm.PlayWhenReady(ctx, l.st, 0, 0); err != nil {
		t.Fatal(err)
	}
	if r := bb.Sync(parts, nil); !r.OK {
		t.Fatal(r.Said)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if snap := l.st.Snapshot(); snap != nil && snap.Playing && snap.FirmwareRunning == 1 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	snap := l.st.Snapshot()
	t.Fatalf("with a part waiting: playing=%v, %d running, want 1", snap.Playing, snap.FirmwareRunning)
}

// Taking a part off a running board leaves the rest running.
func TestRemovingAPartLeavesTheRestRunning(t *testing.T) {
	if testing.Short() {
		t.Skip("starts real firmware")
	}
	bb, ctx := testBoard(t)
	parts := []BoardNode{{Name: "A", Kind: "c"}, {Name: "B", Kind: "r"}, {Name: "C", Kind: "c"}}
	if r := bb.Sync(parts, nil); !r.OK {
		t.Fatal(r.Said)
	}
	l := bb.cur()
	if err := l.sm.PlayWhenReady(ctx, l.st, 0, 0); err != nil {
		t.Fatal(err)
	}
	if r := bb.Sync(parts[:2], nil); !r.OK {
		t.Fatal(r.Said)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if snap := l.st.Snapshot(); snap != nil && snap.Playing && snap.FirmwareRunning == 2 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	snap := l.st.Snapshot()
	t.Fatalf("after taking a part away: playing=%v, %d running, want 2", snap.Playing, snap.FirmwareRunning)
}
