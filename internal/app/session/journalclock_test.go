package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A copied history has to say a message at the moment it was said, so each
// command carries the run's clock from before it ran.
func TestTheHistoryKnowsWhenInTheRun(t *testing.T) {
	store, ctx := openedFixture(t)
	for _, call := range []struct {
		verb   string
		params any
	}{{"sim.settle", nil}, {"sim.run", map[string]any{"for_ms": 60000}}, {"sim.pause", nil}} {
		if _, err := store.Do(ctx, call.verb, call.params); err != nil {
			t.Fatal(err)
		}
	}
	reply, err := store.Do(ctx, "session.journal", nil)
	if err != nil {
		t.Fatal(err)
	}
	log := reply.(map[string]any)["entries"].([]state.JournalEntry)
	settle, run, pause := log[len(log)-3], log[len(log)-2], log[len(log)-1]
	if run.NowMs <= settle.NowMs {
		t.Errorf("settling moved the clock, but the run after it is recorded at %d ms", run.NowMs)
	}
	if run.Playing || !pause.Playing {
		t.Errorf("playing recorded as %v before the run and %v during it", run.Playing, pause.Playing)
	}
}
