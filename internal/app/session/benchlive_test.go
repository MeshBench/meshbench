package session

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

func TestANodeAnExperimentHasIsNotCalledWithoutFirmware(t *testing.T) {
	s := &Sim{}
	if why := s.noCompanion("Ana").Error(); !strings.Contains(why, "runs no firmware") {
		t.Errorf("with no experiment it said %q", why)
	}
	s.bench.take(&engine.Engine{})
	if why := s.noCompanion("Ana").Error(); !strings.Contains(why, "experiment is running") {
		t.Errorf("under an experiment it said %q", why)
	}
}
