package session

import (
	"fmt"
	"slices"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// registerScheduleRemove adds the verbs that take one row off a run's plan.
func registerScheduleRemove(st *state.Store, s *Sim) {
	st.Handle("schedule.remove", func(w *state.World, p any) (any, error) {
		v, ok := numField(p, "index")
		if !ok {
			return nil, badParams("schedule.remove needs an index, counted from 0")
		}
		i, err := placeInList("schedule.remove", v, len(w.Sends), "sends")
		if err != nil {
			return nil, err
		}
		s.sendClock.forget(i)
		gone := w.Sends[i]
		// A new list, because a snapshot being drawn may hold the old one.
		w.Sends = slices.Delete(slices.Clone(w.Sends), i, i+1)
		w.Say(fmt.Sprintf("%s no longer sends at %.1f s", gone.Node, float64(gone.AtMs)/1000))
		return map[string]any{"sends": len(w.Sends)}, nil
	})

	st.Handle("assert.remove", func(w *state.World, p any) (any, error) {
		v, ok := numField(p, "index")
		if !ok {
			return nil, badParams("assert.remove needs an index, counted from 0")
		}
		i, err := placeInList("assert.remove", v, len(w.Assertions), "assertions")
		if err != nil {
			return nil, err
		}
		gone := w.Assertions[i]
		w.Assertions = slices.Delete(slices.Clone(w.Assertions), i, i+1)
		w.Say("assertion removed: " + gone.Kind)
		return map[string]any{"assertions": len(w.Assertions)}, nil
	})
}

// placeInList is the row a verb means, counted from zero. Two rows can
// say exactly the same thing, so the place is the only name one has.
func placeInList(verb string, v float64, n int, of string) (int, error) {
	i := int(v)
	if float64(i) != v || i < 0 || i >= n {
		return 0, badParams("%s: there is nothing at %v; there are %d %s, counted from 0", verb, v, n, of)
	}
	return i, nil
}

// forget drops one send and leaves the rest as they were: a list that looks
// new starts again, and every one-off already sent would go out twice.
func (c *sendClock) forget(i int) {
	if i >= len(c.seen) {
		return
	}
	c.seen = slices.Delete(slices.Clone(c.seen), i, i+1)
	c.lastMs = slices.Delete(slices.Clone(c.lastMs), i, i+1)
}
