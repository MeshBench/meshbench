package firmwarelib

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

func TestPickPrefersDiskThenTheNewestRelease(t *testing.T) {
	rows := []state.FirmwareRow{
		{Role: "simple_repeater", Version: "v1.9.0", Board: "Heltec_v3"},
		{Role: "simple_repeater", Version: "v1.17.1", Board: "Heltec_v3"},
		{Role: "simple_repeater", Version: "nightly-2026-12-15", Board: "Heltec_v3"},
		{Role: "companion_radio", Version: "v1.19.0", Board: "Heltec_v3"},
		{Role: "simple_repeater", Version: "v1.19.0", Board: "RAK_4631"},
	}
	if r, _ := pickImage(rows, "Heltec_v3", "repeater"); r.Version != "v1.17.1" {
		t.Errorf("picked %s, want the newest release v1.17.1", r.Version)
	}
	rows[0].OnDisk = true
	if r, _ := pickImage(rows, "Heltec_v3", "repeater"); r.Version != "v1.9.0" {
		t.Errorf("picked %s, want the build already on disk", r.Version)
	}
	if _, ok := pickImage(rows, "T1000", "repeater"); ok {
		t.Error("picked a build for a board with none")
	}
}

// A board's Bluetooth companion sorts first by name and boots to wait for a
// phone no emulator has, so the pick is its usb twin.
func TestPickPassesOverTheBluetoothCompanion(t *testing.T) {
	rows := []state.FirmwareRow{
		{Role: "companion_radio_ble", Version: "v1.19.0", Board: "LilyGo_TDeck"},
		{Role: "companion_radio_usb", Version: "v1.19.0", Board: "LilyGo_TDeck"},
	}
	if r, _ := pickImage(rows, "LilyGo_TDeck", "companion"); r.Role != "companion_radio_usb" {
		t.Errorf("picked %s, want the usb companion", r.Role)
	}
	if _, ok := pickImage(rows[:1], "LilyGo_TDeck", "companion"); ok {
		t.Error("picked a Bluetooth companion when it was the only one")
	}
}
