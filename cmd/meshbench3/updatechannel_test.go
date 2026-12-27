package main

import (
	"os"
	"regexp"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// The page names a channel in words of its own, and the session refuses one it
// does not know: the button for early releases asked for "dev" and did nothing.
func TestThePageAsksForChannelsTheSessionHas(t *testing.T) {
	page, err := os.ReadFile("frontend/src/lib/Machine.svelte")
	if err != nil {
		t.Fatal(err)
	}
	asked := regexp.MustCompile(`channel: '([a-z]+)'`).FindAllSubmatch(page, -1)
	if len(asked) != 2 {
		t.Fatalf("found %d channel buttons, want 2", len(asked))
	}
	for _, m := range asked {
		if err := new(session.Sim).SetUpdateChannel(&state.World{}, string(m[1])); err != nil {
			t.Errorf("the page asks for %s: %v", m[1], err)
		}
	}
}
