package session

import "testing"

func TestHowManyEventsToKeepIsAChoiceThatStays(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("APPDATA", d)
	st, ctx := bulkSession(t, "One", "Two")
	if n := ask(t, st, ctx, "events.keep", nil)["count"]; n != defaultKeepEvents {
		t.Fatalf("it starts by keeping %v", n)
	}
	for _, bad := range []float64{-1, 5, 20_000.5} {
		if _, err := st.Do(ctx, "events.keep", map[string]any{"count": bad}); err == nil {
			t.Errorf("%v events was accepted", bad)
		}
	}
	ask(t, st, ctx, "events.keep", map[string]any{"count": 0.0})
	if n := ask(t, st, ctx, "events.keep", nil)["count"]; n != 0 {
		t.Errorf("asked for every event, it keeps %v", n)
	}
}
