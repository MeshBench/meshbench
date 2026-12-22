package experiment

import (
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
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
