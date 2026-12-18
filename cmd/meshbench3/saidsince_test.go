package main

import (
	"context"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// A command whose answer has no words of its own is told in what the session
// said doing it: saving a run answers only a path, and must not leave the
// window silent.
func TestASaveSaysWhereItWent(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", d)
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("LOCALAPPDATA", d)
	t.Setenv("APPDATA", d)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := NewField(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}, "off")
	defer b.closeAll()
	if r := b.New(); !r.OK {
		t.Fatal(r.Said)
	}
	r := b.SaveRun("checked")
	if !r.OK || !strings.Contains(r.Said, "saved") {
		t.Fatalf("saving a run said %q", r.Said)
	}
}

func TestSaidSinceKeepsToWhatTheLogHolds(t *testing.T) {
	snap := &state.Snapshot{Log: []string{"a", "b", "c"}, Said: 10}
	if got := saidSince(snap, 9); got != "c" {
		t.Errorf("one line: %q", got)
	}
	if got := saidSince(snap, 7); got != "b; c" {
		t.Errorf("three lines: %q, want the last two", got)
	}
	if got := saidSince(snap, 2); got != "" {
		t.Errorf("more than the log keeps: %q", got)
	}
}
