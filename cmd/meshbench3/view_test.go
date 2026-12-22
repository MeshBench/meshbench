package main

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Six runs planned and none finished read "6 of 6 runs finished".
func TestOnlyFinishedRunsAreCounted(t *testing.T) {
	rows := []state.RunRow{{State: "done"}, {State: "failed"}, {State: "running"}, {State: "queued"}}
	if n := runsDone(rows); n != 2 {
		t.Errorf("%d finished, want 2", n)
	}
}
