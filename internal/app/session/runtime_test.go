package session

import (
	"context"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// The same words sent twice, 45 seconds apart in a fast run, went on the air
// as one message: both carried the second this computer's clock happened to
// say, and every repeater dropped the later one as already heard.
func TestAMessageIsStampedWithTheRunsClockNotThisComputers(t *testing.T) {
	s := &Sim{eng: engine.New(nil, engine.Config{Seed: 1, StepMs: 1000})}
	first := s.runTime()
	if first.Unix() != scenarioEpoch {
		t.Errorf("a run starts at %v, want the epoch its nodes are set to", first.UTC())
	}
	for range 45 {
		if err := s.eng.Step(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.runTime().Sub(first); got != 45*time.Second {
		t.Errorf("45 seconds into the run its clock had moved %v", got)
	}
}
