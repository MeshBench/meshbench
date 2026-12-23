package experiment

import (
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// No time is given until a cell has finished, and then it is the pace of the
// ones that have.
func TestTheTimeLeftComesFromTheCellsDone(t *testing.T) {
	now := time.Now()
	e := &experiment{running: true, began: now.Add(-30 * time.Second)}
	e.Arms, e.Seeds = make([]session.ExpArm, 2), []uint64{1, 2, 3}
	if left, ok := e.leftSeconds(now); ok {
		t.Errorf("%d s promised before anything had run", left)
	}
	e.results = make([]Result, 2)
	if left, ok := e.leftSeconds(now); !ok || left != 60 {
		t.Errorf("4 cells left at 15 s each came to %d", left)
	}
}

// A new run showed the last one's six finished cells and its verdict until the
// first of its own came in.
func TestANewRunStartsWithNothingFinished(t *testing.T) {
	e := newExperiment()
	w := &state.World{Experiment: []state.ArmSummary{{Arm: "old", Runs: 6}}, ExperimentVerdict: "old is better", ExperimentWarning: "x"}
	e.clearShown(w)
	if len(w.Experiment) != 0 || w.ExperimentVerdict != "" || w.ExperimentWarning != "" {
		t.Errorf("still showing %+v %q", w.Experiment, w.ExperimentVerdict)
	}
	for _, r := range w.ExperimentRuns {
		if r.State == "done" {
			t.Errorf("%+v is already done", r)
		}
	}
}
