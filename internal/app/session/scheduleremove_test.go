package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Removing one send used to mean clearing the list and adding the rest back,
// which sent every one-off that had already gone out a second time.
func TestRemovingASendLeavesTheOthersAsSaid(t *testing.T) {
	st, s := state.New(10), &Sim{}
	registerScheduleRemove(st, s)
	plan := []state.Send{{Node: "A", Command: "advert"}, {Node: "B", Command: "advert"}, {Node: "C", Command: "advert"}}
	st.HandleInternal("test.plan", func(w *state.World, _ any) (any, error) {
		w.Sends = plan
		w.Assertions = []state.Assertion{{Kind: "delivered"}, {Kind: "missed"}}
		return nil, nil
	})
	go st.Run(t.Context())
	if _, err := st.Do(t.Context(), "test.plan", nil); err != nil {
		t.Fatal(err)
	}
	s.sendClock = sendClock{lastMs: []int64{100, 200, -1}, seen: plan}
	if _, err := st.Do(t.Context(), "schedule.remove", map[string]any{"index": 0.0}); err != nil {
		t.Fatal(err)
	}
	left := st.Snapshot().Sends
	if len(left) != 2 || left[0].Node != "B" {
		t.Fatalf("left %+v", left)
	}
	if !sameSends(s.sendClock.seen, left) || s.sendClock.lastMs[0] != 200 || s.sendClock.lastMs[1] != -1 {
		t.Errorf("the clock forgot what was said: %+v", s.sendClock)
	}
	if _, err := st.Do(t.Context(), "assert.remove", map[string]any{"index": 1.0}); err != nil {
		t.Fatal(err)
	}
	if a := st.Snapshot().Assertions; len(a) != 1 || a[0].Kind != "delivered" {
		t.Errorf("assertions left %+v", a)
	}
	for _, bad := range []any{nil, map[string]any{"index": 7.0}, map[string]any{"index": -1.0}, map[string]any{"index": 0.5}} {
		if _, err := st.Do(t.Context(), "assert.remove", bad); err == nil {
			t.Errorf("%v was taken", bad)
		}
	}
}
