package session

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A node placed after the network was opened draws its transmissions like
// any other. The trail index used to be taken once, when the network was
// opened, so every later node - every node on a breadboard - sent and was
// heard with nothing drawn.
func TestANodeAddedLaterDrawsItsTrails(t *testing.T) {
	st := state.New(10)
	Register(st, &Sim{gpuAsked: true})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.Run(ctx)
	if _, err := st.Do(ctx, "project.new", nil); err != nil {
		t.Fatal(err)
	}
	for _, n := range []map[string]any{
		{"name": "Feeder", "kind": "simple-repeater", "lat": 56.30, "lon": -3.30},
		{"name": "Ear", "kind": "simple-repeater", "lat": 56.31, "lon": -3.30},
	} {
		if _, err := st.Do(ctx, "nodes.place", n); err != nil {
			t.Fatal(err)
		}
	}
	// One flood text frame, a tenth of a second into its day.
	csv := filepath.Join(t.TempDir(), "day.csv")
	if err := os.WriteFile(csv, []byte("timestamp,raw_packet\n1797379200.100,0900010203040506070809\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Do(ctx, "replay.frames", map[string]any{"node": "Feeder", "file": csv}); err != nil {
		t.Fatal(err)
	}
	var trails []state.Trail
	for i := 0; i < 300 && len(trails) == 0; i++ {
		if _, err := st.Do(ctx, "sim.step", nil); err != nil {
			t.Fatal(err)
		}
		trails = st.Snapshot().Trails
	}
	if len(trails) == 0 {
		t.Fatal("the feeder's frame drew no trail")
	}
	nodes := st.Snapshot().Nodes
	if f := trails[0].From; f < 0 || f >= len(nodes) || nodes[f].Name != "Feeder" {
		t.Errorf("the trail starts at node %d, not the feeder", f)
	}
}
