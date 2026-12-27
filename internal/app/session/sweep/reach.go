package sweep

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// reach is how many nodes each message of one arm got to, over its runs.
//
// The deliveries alone rise with the rate on any mesh that is not at a
// standstill, so a mesh losing two messages in three reads as one doing more.
type reach struct{ mean, low, high float64 }

// reachOf is not ok where the arm never ran, or nobody counted what it sent.
func reachOf(m *state.Matrix, arm int, r state.MatrixRow) (reach, bool) {
	if arm >= len(m.Sent) || m.Sent[arm] == 0 || r.Runs == 0 {
		return reach{}, false
	}
	n := float64(m.Sent[arm])
	return reach{mean: r.Mean / n, low: r.Low / n, high: r.High / n}, true
}

// worse is how far a message's reach falls before the mesh is not keeping up.
// The runs of one rate differ by less than this among themselves.
const worse = 0.15

// saturation says at what rate the mesh stopped keeping up, against the
// gentlest one tried. Empty where the matrix is not a sweep, or too little of
// it ran to say.
func saturation(m *state.Matrix, rows []state.MatrixRow) string {
	if len(rows) == 0 {
		return ""
	}
	first, ok := reachOf(m, 0, rows[0])
	if !ok || first.mean == 0 {
		return ""
	}
	last := ""
	for i, r := range rows[1:] {
		got, ok := reachOf(m, i+1, r)
		if !ok {
			continue
		}
		last = r.Arm
		if fall := 1 - got.mean/first.mean; fall > worse {
			return fmt.Sprintf("The mesh stops keeping up at one message %s: each reaches %.1f nodes, "+
				"against %.1f at one %s.", r.Arm, got.mean, first.mean, rows[0].Arm)
		}
	}
	if last == "" {
		return ""
	}
	return fmt.Sprintf("The mesh keeps up at every rate tried, as far as one message %s.", last)
}
