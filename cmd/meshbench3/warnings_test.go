package main

import (
	"context"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// A network that would not open at start was said before the page listened, so
// nobody heard it: the window came up empty with no word why.
func TestAWarningWaitsForThePage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := NewField(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}, "off")
	defer b.closeAll()
	if r := b.New(); !r.OK {
		t.Fatal(r.Said)
	}
	b.warn("Could not open nowhere.json")
	b.refresh(true)
	v := b.View()
	if len(v.Warnings) != 1 || !strings.Contains(v.Warnings[0].Text, "nowhere.json") {
		t.Fatalf("the view carries %+v", v.Warnings)
	}
	if v.Factor <= 0 {
		t.Errorf("the view says the speed is %g", v.Factor)
	}
}
