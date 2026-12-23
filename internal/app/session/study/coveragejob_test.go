package study

import (
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A coverage study runs for minutes beside the session. Opening a smaller
// network while one ran read past the end of the new one's nodes, and took the
// whole application down.
func TestOpeningAnotherNetworkDoesNotStopACoverageStudy(t *testing.T) {
	no := false
	st, s := groundStudy(t, &no)
	st.Handle("test.open_smaller", func(_ *state.World, _ any) (any, error) {
		s.BuildSeeded([]scenario.Node{nodeAt("Alone", scenario.SimpleRepeater, 56.2, -3.2)}, 869.525, 1)
		return nil, nil
	})
	ended := make(chan state.Job, 1)
	st.HandleInternal("job.progress", func(_ *state.World, p any) (any, error) {
		if j, ok := p.(state.Job); ok && j.Finished {
			ended <- j
		}
		return nil, nil
	})
	if _, err := st.Do(t.Context(), "coverage.start", "gaps"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Do(t.Context(), "test.open_smaller", nil); err != nil {
		t.Fatal(err)
	}
	// No terrain here, so the study fails: it has to end and say why, where
	// its bar used to run for ever.
	select {
	case j := <-ended:
		if !j.Failed || !strings.Contains(j.What, "could be worked out") {
			t.Errorf("the study ended as %+v", j)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("the study never finished")
	}
}
