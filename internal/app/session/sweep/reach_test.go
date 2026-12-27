package sweep

import (
	"math"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

func swept(values ...float64) *state.Matrix {
	p := DefaultPlan("Ana")
	m := &state.Matrix{Metric: "delivered", Seeds: []uint64{1}, Values: values}
	for _, a := range p.Arms {
		m.Arms, m.Sent = append(m.Arms, a.Name), append(m.Sent, a.messages(p.ForMs))
	}
	return m
}

// Every rate delivered more than the last while each message got to a third as
// many nodes, and the deliveries alone read as a mesh doing better.
func TestASweepSaysWhereTheMeshStopsKeepingUp(t *testing.T) {
	got := Answer(swept(44, 57, 85, 114))
	arms := got["arms"].([]map[string]any)
	if arms[0]["sent"] != 8 || arms[0]["each"] != 5.5 || arms[3]["each"] != 1.9 {
		t.Errorf("the arms read %v", arms)
	}
	if s, _ := got["found"].(string); !strings.HasPrefix(s, "The mesh stops keeping up at one message every 2 s: each reaches 3.8") {
		t.Errorf("found %q", s)
	}
	if s := Answer(swept(40, 75, 150, 300))["found"]; s != "The mesh keeps up at every rate tried, as far as one message every 500 ms." {
		t.Errorf("a mesh that kept up is told %q", s)
	}
	if s, ok := Answer(swept(40, math.NaN(), math.NaN(), math.NaN()))["found"]; ok {
		t.Errorf("a sweep stopped at its first rate found %q", s)
	}
}

// An experiment's matrix is read through the same verb, and offered nothing.
func TestAnExperimentHasNoReach(t *testing.T) {
	m := swept(44, 57, 85, 114)
	m.Sent = nil
	got := Answer(m)
	if _, ok := got["found"]; ok {
		t.Error("an experiment is told where it saturated")
	}
	if _, ok := got["arms"].([]map[string]any)[0]["each"]; ok {
		t.Error("an experiment's arm has a reach")
	}
}
