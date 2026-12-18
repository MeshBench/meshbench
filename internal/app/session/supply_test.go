package session_test

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// A board with no cells fitted keeps none: a zero capacity alone reads as
// "not said" and takes the default pack, so it is said outright.
func TestNoBatteryIsKeptNotDefaulted(t *testing.T) {
	sim := &session.Sim{}
	sim.SetSupply("R", session.Supply{NoBattery: true})
	if c := sim.Supply("R").Battery.CapacityMAh; c != 0 {
		t.Fatalf("no battery came back as %.0f mAh", c)
	}
	sim.SetSupply("S", session.Supply{})
	if c := sim.Supply("S").Battery.CapacityMAh; c <= 0 {
		t.Fatal("an unsaid battery did not take the default pack")
	}
}
