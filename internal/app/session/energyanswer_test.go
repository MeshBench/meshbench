package session_test

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// A year asked for comes back in the answer, so the button that asked has
// something to show and a script need not read the status line.
func TestTheYearComesBackInTheAnswer(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("APPDATA", d)
	t.Setenv("MESHBENCH_ENERGY", "1")
	st, _ := session.Boot(session.Options{NoPrefs: true, Headless: true})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.Run(ctx)
	if _, err := st.Do(ctx, "project.new", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Do(ctx, "nodes.place", map[string]any{"name": "Hill", "lat": 56.2, "lon": -3.2, "kind": "simple-repeater"}); err != nil {
		t.Fatal(err)
	}
	v, err := st.Do(ctx, "node.energy", "Hill")
	if err != nil {
		t.Fatal(err)
	}
	m, _ := v.(map[string]any)
	soc, _ := m["daily_min_soc"].([]float64)
	if len(soc) != 365 || m["worst_day"] == nil || m["worst_soc"] == nil || m["autonomy_days"] == nil {
		t.Fatalf("the answer lacks the year: %d days, %v", len(soc), m)
	}
}
