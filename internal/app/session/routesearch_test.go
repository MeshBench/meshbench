package session

import (
	"context"
	"errors"
	"runtime"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A route search says which pair it is for and when it has finished, and an
// answer for a pair nobody is asking about any more is dropped: picking two
// pairs in quick succession must not show the first pair's routes under the
// second.
func TestARouteSearchIsTrackedAndAnOvertakenOneIsDropped(t *testing.T) {
	st := state.New(10)
	Register(st, &Sim{gpuAsked: true})
	// Stands in for plan.routes starting a search, without a network to plan on.
	st.HandleInternal("test.searching", func(w *state.World, p any) (any, error) {
		w.RouteSearch = p.(state.RouteSearch)
		return nil, nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go st.Run(ctx)
	for !st.Running() {
		runtime.Gosched()
	}
	search := func() state.RouteSearch { return st.Snapshot().RouteSearch }
	set := func(p plannedRoutes) {
		t.Helper()
		if _, err := st.Do(ctx, "plan.set", p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.Do(ctx, "plan.set", "not an answer"); err == nil {
		t.Error("plan.set took something that is not a search's answer")
	}
	_, _ = st.Do(ctx, "test.searching", state.RouteSearch{From: "B", To: "C", Busy: true})
	set(plannedRoutes{from: "A", to: "C", routes: []state.Route{{Hops: 9}}})
	if s := search(); !s.Busy || len(st.Snapshot().Routes) != 0 {
		t.Fatalf("an overtaken search landed: %+v %v", s, st.Snapshot().Routes)
	}
	set(plannedRoutes{from: "B", to: "C", routes: []state.Route{{Hops: 2}}})
	if s := search(); s.Busy || s.Failed != "" || len(st.Snapshot().Routes) != 1 || st.Snapshot().Routes[0].Hops != 2 {
		t.Fatalf("the search's own answer did not land: %+v %v", s, st.Snapshot().Routes)
	}
	_, _ = st.Do(ctx, "test.searching", state.RouteSearch{From: "B", To: "D", Busy: true})
	set(plannedRoutes{from: "B", to: "D", err: errors.New("no path")})
	if s := search(); s.Busy || s.Failed != "no path" {
		t.Fatalf("a failed search did not say why: %+v", s)
	}
}

// Named ends are checked and leave the selection alone; without them the
// search runs between the selection, as it always has.
func TestRouteEndsAreNamedOrSelected(t *testing.T) {
	w := &state.World{Nodes: []state.Node{{Name: "A"}, {Name: "B", Selected: true}, {Name: "C", Selected: true}}}
	for _, c := range []struct {
		p        any
		from, to string
		bad      bool
	}{
		{map[string]any{"from": "A", "to": "C"}, "A", "C", false},
		{map[string]any{}, "B", "C", false},
		{nil, "B", "C", false},
		{map[string]any{"from": "A"}, "", "", true},
		{map[string]any{"from": "A", "to": "Z"}, "", "", true},
		{map[string]any{"from": "A", "to": "A"}, "", "", true},
	} {
		from, to, err := routeEnds(w, c.p)
		if (err != nil) != c.bad || from != c.from || to != c.to {
			t.Errorf("%v: got %q %q %v", c.p, from, to, err)
		}
	}
	if !w.Nodes[1].Selected || w.Nodes[0].Selected {
		t.Error("naming the ends moved the selection")
	}
	w.Nodes[2].Selected = false
	if _, _, err := routeEnds(w, nil); err == nil {
		t.Error("one selected node was taken as a pair")
	}
}
