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
