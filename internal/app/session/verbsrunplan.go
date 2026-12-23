// Saving a run and planning a route - the questions bigger than one tick that
// still live in core.
//
// Named for what it holds. It was verbssweep.go long after the sweep verbs
// left for their own package, so the one file a reader would open looking for
// run.save was the one file named after something else entirely.
package session

import (
	"context"
	"fmt"
	"slices"

	"github.com/MeshBench/meshbench/internal/app/state"
)

func registerRunAndPlanVerbs(st *state.Store, s *Sim) {
	st.Handle("run.save", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "name")
		if name == "" {
			name = "run"
		}
		// Saved from the snapshot rather than from the world, so what is
		// recorded is exactly what was on screen when somebody pressed save.
		path, err := SaveRun(name, st.Snapshot(), BuildOf(s))
		if err != nil {
			return nil, err
		}
		w.Say("saved " + path)
		return map[string]any{"path": path}, nil
	})

	st.Handle("plan.routes", func(w *state.World, p any) (any, error) {
		from, to, err := routeEnds(w, p)
		if err != nil {
			return nil, err
		}
		w.Routes, w.RouteSearch = nil, state.RouteSearch{From: from, To: to, Busy: true, Gap: gapBetween(w, from, to)}
		gap := w.RouteSearch.Gap
		w.Say("searching for routes between " + from + " and " + to)
		search := s.routesBetween(from, to, slices.Clone(w.Links))
		go func() {
			routes, err := search()
			_, _ = st.Do(context.Background(), "plan.set", plannedRoutes{from, to, routes, err})
		}()
		out := map[string]any{"from": from, "to": to}
		if gap != nil {
			out["gap"] = map[string]any{"a": gap.A, "b": gap.B, "km": gap.Km}
		}
		return out, nil
	})

	// plan.set lands a search's answer, unless a newer search for another
	// pair has started since: two quick picks must not end with the first
	// pair's routes shown under the second.
	st.HandleInternal("plan.set", func(w *state.World, p any) (any, error) {
		got, ok := p.(plannedRoutes)
		if !ok {
			return nil, WrongCallback("plan.set")
		}
		if got.from != w.RouteSearch.From || got.to != w.RouteSearch.To {
			return nil, nil
		}
		w.RouteSearch.Busy = false
		if got.err != nil {
			w.RouteSearch.Failed = got.err.Error()
			w.Say("planning: " + got.err.Error())
			return nil, nil //nolint:nilerr // the failure is reported above; the callback itself did its job
		}
		w.Routes = got.routes
		w.Say(fmt.Sprintf("%d route(s) found", len(got.routes)))
		return map[string]any{"routes": len(got.routes)}, nil
	})
}

// plannedRoutes is one search's answer, carrying the pair it was for.
type plannedRoutes struct {
	from, to string
	routes   []state.Route
	err      error
}

// routeEnds are the two nodes a search runs between: the ones named, or else
// the first and last selected. Naming them lets a panel ask without moving the
// selection, which would take the inspector off that panel.
func routeEnds(w *state.World, p any) (string, string, error) {
	from, _ := stringField(p, "from")
	to, _ := stringField(p, "to")
	if from != "" || to != "" {
		for _, n := range []string{from, to} {
			if n == "" {
				return "", "", fmt.Errorf("name both ends, from and to, or neither to plan between the selection")
			}
			if _, ok := findNode(w.Nodes, n); !ok {
				return "", "", fmt.Errorf("no node called %q", n)
			}
		}
		if from == to {
			return "", "", fmt.Errorf("from and to are the same node")
		}
		return from, to, nil
	}
	var picked []string
	for i := range w.Nodes {
		if w.Nodes[i].Selected {
			picked = append(picked, w.Nodes[i].Name)
		}
	}
	if len(picked) < 2 {
		return "", "", fmt.Errorf("select two nodes to plan between, or name them with from and to")
	}
	return picked[0], picked[len(picked)-1], nil
}
