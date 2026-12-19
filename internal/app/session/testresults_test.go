package session

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A script's checks are kept in the session, counted, and written beside a
// capture file that is running.
func TestRecordedResultsAreKeptAndGoBesideTheCapture(t *testing.T) {
	store := state.New(10)
	Register(store, &Sim{})
	capture := filepath.Join(t.TempDir(), "run.pcapng")
	store.HandleInternal("test.capture_at", func(w *state.World, _ any) (any, error) {
		w.CapturePath = capture
		return nil, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	go store.Run(ctx)
	do := func(verb string, p map[string]any) map[string]any {
		r, err := store.Do(ctx, verb, p)
		if err != nil {
			t.Fatalf("%s: %v", verb, err)
		}
		m, _ := r.(map[string]any)
		return m
	}
	if _, err := store.Do(ctx, "test.record", map[string]any{"name": "no pass given"}); err == nil {
		t.Fatal("a result with no verdict was taken")
	}
	do("test.record", map[string]any{"name": "R1 relays the extra region", "pass": true})
	do("test.capture_at", nil)
	got := do("test.record", map[string]any{"name": "R2 stays quiet", "pass": false, "want": []any{"R1"}, "got": []any{"R1", "R2"}})
	if got["passed"] != 1 || got["failed"] != 1 || got["sidecar"] != filepath.Join(filepath.Dir(capture), "run.results.json") {
		t.Fatalf("answer: %v", got)
	}
	b, err := os.ReadFile(got["sidecar"].(string))
	if err != nil {
		t.Fatal(err)
	}
	var side struct {
		Results []state.TestResult `json:"results"`
	}
	if json.Unmarshal(b, &side) != nil || len(side.Results) != 2 || side.Results[1].Got != `["R1","R2"]` {
		t.Fatalf("sidecar: %s", b)
	}
	if n := len(store.Snapshot().Results); n != 2 {
		t.Fatalf("the window would see %d results", n)
	}
	do("test.clear", nil)
	if all := do("test.results", nil); all["total"] != 0 {
		t.Fatalf("after clear: %v", all)
	}
}
