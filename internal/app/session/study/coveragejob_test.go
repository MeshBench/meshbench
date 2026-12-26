package study

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/antenna"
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

type level struct{}

func (level) ElevationM(_, _ float64) (float64, bool) { return 100, true }

// A study of a big network runs for minutes, so its bar moves inside a node
// rather than between them, and pressing Stop ends it with nothing drawn.
func TestACoverageStudyMovesAndCanBeStopped(t *testing.T) {
	st := state.New(10)
	study, stop := context.WithCancel(t.Context())
	var bars []state.Job
	var ended, drawn bool
	st.HandleInternal("job.progress", func(_ *state.World, p any) (any, error) {
		if j, ok := p.(state.Job); ok {
			bars = append(bars, j)
			stop()
		}
		return nil, nil
	})
	st.HandleInternal("job.done", func(_ *state.World, _ any) (any, error) { ended = true; return nil, nil })
	st.HandleInternal("coverage.combined", func(_ *state.World, _ any) (any, error) { drawn = true; return nil, nil })
	go st.Run(t.Context())
	nodes := []scenario.Node{nodeAt("A", scenario.SimpleRepeater, 56.2, -3.2), nodeAt("B", scenario.SimpleRepeater, 56.3, -3.2)}
	for i := range nodes {
		nodes[i].Antenna = antenna.Mounted{Pattern: antenna.Dipole{}, Polarisation: "vertical"}
	}
	runCoverage(study, st, coverageJob{mode: "gaps", ground: level{}, nodes: nodes,
		south: 56, north: 56.5, west: -3.5, east: -3, w: 64, h: 64})
	if len(bars) == 0 || bars[0].Done == 0 || bars[0].Total != 128 {
		t.Errorf("the bar said %+v", bars)
	}
	if !ended || drawn {
		t.Errorf("stopped: ended %v, drawn %v", ended, drawn)
	}
}
