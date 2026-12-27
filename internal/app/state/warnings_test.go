package state

import "testing"

// "Ridgeback stopped answering" stayed on screen under a network with no
// Ridgeback in it, while settings that could not be saved are still not saved
// whichever network is open.
func TestWarningsAboutANetworkGoWithIt(t *testing.T) {
	var w World
	w.Warn("settings not saved")
	w.WarnOfNetwork("Ridgeback stopped answering")
	w.DismissOfNetwork()
	if len(w.Warnings) != 1 || w.Warnings[0].Text != "settings not saved" {
		t.Fatalf("kept %+v", w.Warnings)
	}
}

// "Heltec V3 did not start" stayed on screen under a Heltec V3 that was
// running, because only a person could put it away.
func TestANodeThatStartsTakesItsWarningWithIt(t *testing.T) {
	var w World
	w.WarnNotStarted("Ridgeback", "Ridgeback did not start: no emulator")
	w.WarnNotStarted("Old Chapel", "Old Chapel did not start: no emulator")
	w.Stats = []NodeStat{{Name: "Ridgeback", Running: true}, {Name: "Old Chapel"}}
	w.DismissStarted()
	if len(w.Warnings) != 1 || w.Warnings[0].notStarted != "Old Chapel" {
		t.Fatalf("kept %+v", w.Warnings)
	}
}
