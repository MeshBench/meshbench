package nodeantenna_test

import "testing"

func TestAnInterferenceSourceIsSetAndRead(t *testing.T) {
	st, ctx := newSim(t)
	if _, err := st.Do(ctx, "nodes.place", map[string]any{"name": "Meter", "lat": 56.7, "lon": -3.7, "kind": "emitter"}); err != nil {
		t.Fatal(err)
	}
	if a := got(t, st, ctx, "node.emitter", "Meter"); a["on_pct"] != 100.0 || a["burst_ms"] != 10.0 {
		t.Errorf("as placed: %v", a)
	}
	got(t, st, ctx, "node.emitter", map[string]any{"node": "Meter", "on_pct": 1, "burst_ms": 47})
	if a := got(t, st, ctx, "node.emitter", "Meter"); a["on_pct"] != 1.0 || a["burst_ms"] != 47.0 {
		t.Errorf("after setting both: %v", a)
	}
	for _, bad := range []any{
		"Mast",
		map[string]any{"node": "Meter", "on_pct": 0},
		map[string]any{"node": "Meter", "burst_ms": 0},
	} {
		if _, err := st.Do(ctx, "node.emitter", bad); err == nil {
			t.Errorf("%v was taken", bad)
		}
	}
}
