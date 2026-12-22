package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A network opened again had its nodes still marked running from before, so
// whatever waited for their firmware carried on without any.
func TestANetworkJustOpenedHasNothingRunning(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	st := state.New(10)
	Register(st, &Sim{gpuAsked: true})
	st.Handle("test.ran", func(w *state.World, _ any) (any, error) {
		w.Stats = []state.NodeStat{{Name: "Ana", Running: true, State: "running"}}
		return nil, nil
	})
	go st.Run(t.Context())
	for _, v := range []string{"test.ran", "project.new"} {
		if _, err := st.Do(t.Context(), v, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, x := range st.Snapshot().Stats {
		if x.Running || x.State == "running" {
			t.Errorf("%s is still marked running", x.Name)
		}
	}
}
