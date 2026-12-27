package session

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// openBlank is a session on an empty network with the named repeaters on it.
func openBlank(t *testing.T, names ...string) (*Sim, func(verb string, p any) map[string]any) {
	t.Helper()
	s, do, _ := openStoppable(t, names...)
	return s, do
}

// openHeld is openBlank with its store stopped, for a test that calls the
// session itself: two callers at once is a race the application never has.
func openHeld(t *testing.T, names ...string) *Sim {
	t.Helper()
	s, _, stop := openStoppable(t, names...)
	stop()
	return s
}

func openStoppable(t *testing.T, names ...string) (*Sim, func(verb string, p any) map[string]any, func()) {
	t.Helper()
	store, s := state.New(10), &Sim{}
	Register(store, s)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	ended := make(chan struct{})
	go func() { store.Run(ctx); close(ended) }()
	do := func(verb string, p any) map[string]any {
		t.Helper()
		v, err := store.Do(ctx, verb, p)
		if err != nil {
			t.Fatalf("%s: %v", verb, err)
		}
		m, _ := v.(map[string]any)
		return m
	}
	do("project.new", nil)
	for i, n := range names {
		do("nodes.place", map[string]any{"name": n, "lat": 56.2 + float64(i)/100, "lon": -3.2})
	}
	return s, do, func() { cancel(); <-ended }
}

func namesIn(s *Sim) []string {
	out := []string{}
	for _, n := range s.nodes {
		out = append(out, n.Name)
	}
	return out
}

func TestUndoAndRedoWalkBackThroughEveryKindOfEdit(t *testing.T) {
	s, do := openBlank(t, "A", "B")
	do("nodes.move", map[string]any{"node": "A", "lat": 56.5, "lon": -3.5})
	do("node.rename", map[string]any{"node": "A", "to": "Hill"})
	do("link.pin", map[string]any{"a": "Hill", "b": "B", "loss_db": 120.0})
	do("nodes.delete", map[string]any{"node": "B"})
	end := s.design(&state.World{})

	do("edit.undo", nil)
	if got := namesIn(s); !reflect.DeepEqual(got, []string{"Hill", "B"}) || len(s.pinned) != 1 {
		t.Fatalf("after undoing the delete: %v, %d pins", got, len(s.pinned))
	}
	do("edit.undo", nil)
	if len(s.pinned) != 0 {
		t.Fatal("the pin is still there")
	}
	do("edit.undo", nil)
	if got := namesIn(s); !reflect.DeepEqual(got, []string{"A", "B"}) {
		t.Fatalf("after undoing the rename: %v", got)
	}
	do("edit.undo", nil)
	if got := s.nodes[0].Position.Lat; got != 56.2 {
		t.Fatalf("the move was not undone: %v", got)
	}
	for range 4 {
		do("edit.redo", nil)
	}
	if got := s.design(&state.World{}); !reflect.DeepEqual(got.nodes, end.nodes) || !reflect.DeepEqual(got.pins, end.pins) {
		t.Fatalf("redo ended somewhere else: %+v", got)
	}
}

func TestANewEditLeavesNothingToRedo(t *testing.T) {
	s, do := openBlank(t, "A")
	do("nodes.move", map[string]any{"node": "A", "lat": 56.5, "lon": -3.5})
	do("edit.undo", nil)
	do("nodes.place", map[string]any{"name": "B", "lat": 56.1, "lon": -3.1})
	if len(s.edits.undone) != 0 {
		t.Fatal("the undone move could still be redone over a newer change")
	}
}

func TestOpeningAnotherNetworkForgetsTheEdits(t *testing.T) {
	s, do := openBlank(t, "A")
	do("project.new", nil)
	if len(s.edits.done)+len(s.edits.undone) != 0 {
		t.Fatal("a new network can undo into the last one")
	}
}

func TestADuplicateIsAnotherDeviceWithTheSameSettings(t *testing.T) {
	s, do := openBlank(t, "Ridge", "Ridge 2")
	do("nodes.regions", map[string]any{"regions": []any{"sco"}, "node": "Ridge"})
	s.nodes[0].PublicKey = "aa"
	made := do("nodes.duplicate", map[string]any{"names": []any{"Ridge"}})["made"].([]string)
	if !reflect.DeepEqual(made, []string{"Ridge 3"}) {
		t.Fatalf("made %v", made)
	}
	a, c := s.nodes[0], s.nodes[2]
	if c.PublicKey != "" {
		t.Error("the copy claims to be the real node")
	}
	if !reflect.DeepEqual(c.Regions, a.Regions) || c.HeightAGLm != a.HeightAGLm || c.Radio != a.Radio {
		t.Errorf("the copy differs: %+v", c)
	}
	if c.Position == a.Position {
		t.Error("the copy is under the original")
	}
	do("edit.undo", nil)
	if len(s.nodes) != 2 {
		t.Fatalf("%d nodes after undo", len(s.nodes))
	}
}

// Raising the node a coverage is of left the old reach on the map.
func TestANodesCoverageFollowsTheNode(t *testing.T) {
	s := openHeld(t, "A", "B")
	drawn := 0
	s.edits.redraw = func() { drawn++ }
	w := &state.World{Coverage: &state.Coverage{Node: "A"}}
	for i, want := range []int{1, 1} {
		nodes := append([]scenario.Node(nil), s.nodes...)
		nodes[i].HeightAGLm += 5
		if _, err := s.noteEdit(w, "nodes.antenna", nil, func() (any, error) { s.nodes = nodes; return nil, nil }); err != nil {
			t.Fatal(err)
		}
		if drawn != want {
			t.Errorf("after raising %s it was drawn again %d times", nodes[i].Name, drawn)
		}
	}
}

// A removed node's coverage stayed on the map, over a place with nothing in it.
func TestANodesCoverageGoesWithTheNode(t *testing.T) {
	s := openHeld(t, "A", "B")
	for _, c := range []struct {
		of   string
		left bool
	}{{"A", false}, {"B", true}, {"the whole network", true}} {
		w := &state.World{Coverage: &state.Coverage{Node: c.of}}
		all := s.nodes
		if _, err := s.noteEdit(w, "nodes.delete", nil, func() (any, error) { s.nodes = all[1:]; return nil, nil }); err != nil {
			t.Fatal(err)
		}
		s.nodes = all
		if (w.Coverage != nil) != c.left {
			t.Errorf("with A removed, coverage of %s is still drawn: %v", c.of, w.Coverage != nil)
		}
	}
}
