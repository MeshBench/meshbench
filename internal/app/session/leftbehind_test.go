package session

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A network opened over one that has run starts with nothing: the last one's
// clock, timeline, scoreboard and coverage stayed on screen until play.
func TestOpeningANetworkLeavesTheLastOnesRunBehind(t *testing.T) {
	st := state.New(10)
	s := &Sim{gpuAsked: true}
	Register(st, s)
	st.Handle("test.ran", func(w *state.World, _ any) (any, error) {
		w.NowMs, w.EventTotal = 488_900, 1052
		w.Events = []state.Event{{}}
		w.Counts.Sent = 1052
		w.Trails, w.Packet = []state.Trail{{}}, &state.Packet{}
		w.Scores = []state.Score{{}}
		w.Coverage = &state.Coverage{Node: "Alpha"}
		w.Results = []state.TestResult{{}}
		return nil, nil
	})
	st.Handle("test.left", func(w *state.World, _ any) (any, error) {
		left := map[string]bool{
			"the clock":     w.NowMs != 0,
			"the timeline":  len(w.Events) != 0 || w.EventTotal != 0 || w.Counts != (state.EventCounts{}),
			"trails":        len(w.Trails) != 0,
			"a packet":      w.Packet != nil,
			"a scoreboard":  len(w.Scores) != 0,
			"coverage":      w.Coverage != nil,
			"check results": len(w.Results) != 0,
		}
		return left, nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.Run(ctx)
	s.build([]scenario.Node{repeaterNode("Alpha")}, 869.618)

	fixture := filepath.Join("..", "..", "..", "fixtures", "fixture-fem-e22.json")
	for verb, params := range map[string]any{
		"project.new":  nil,
		"project.open": map[string]any{"path": fixture},
	} {
		if _, err := st.Do(ctx, "test.ran", nil); err != nil {
			t.Fatal(err)
		}
		if _, err := st.Do(ctx, verb, params); err != nil {
			t.Fatalf("%s: %v", verb, err)
		}
		got, _ := st.Do(ctx, "test.left", nil)
		for what, still := range got.(map[string]bool) {
			if still {
				t.Errorf("%s left %s of the last network", verb, what)
			}
		}
	}
}
