package experiment

import (
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// An experiment's arms against its seeds is the heatmap under its results; a
// failed cell and one not yet run are blank rather than zero.
func TestAnExperimentPublishesItsArmsAgainstItsSeeds(t *testing.T) {
	e := &experiment{
		Arms:  []session.ExpArm{{Label: "a"}, {Label: "b"}},
		Seeds: []uint64{1, 2},
		results: []Result{
			{Arm: "a", Seed: 1, Delivered: 40}, {Arm: "a", Seed: 2, Delivered: 42},
			{Arm: "b", Seed: 1, Err: "the firmware did not start"},
		},
	}
	m := e.deliveredMatrix()
	if len(m.Arms) != 2 || len(m.Seeds) != 2 || len(m.Values) != 4 {
		t.Fatalf("matrix %+v", m)
	}
	if m.Values[0] != 40 || m.Values[1] != 42 {
		t.Errorf("arm a is %v, want 40 42", m.Values[:2])
	}
	if !math.IsNaN(m.Values[2]) || !math.IsNaN(m.Values[3]) {
		t.Errorf("a failed cell and one not run should be blank: %v", m.Values[2:])
	}
}
