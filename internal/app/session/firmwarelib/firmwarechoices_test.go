package firmwarelib

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Change build offers this node's role's builds for this computer, newest
// release first, with somebody's own after them.
func TestChoicesAreThisRolesHostBuildsNewestFirst(t *testing.T) {
	lib := []state.FirmwareRow{
		{Role: "simple_repeater", Version: "repeater-v1.9.0"},
		{Role: "simple_repeater", Version: "main", OnDisk: true},
		{Role: "simple_repeater", Version: "repeater-v1.19.0"},
		{Role: "simple_repeater", Version: "repeater-v1.17.1", OnDisk: true},
		{Role: "simple_repeater", Version: "v1.19.0", Board: "Heltec_v3"},
		{Role: "companion_radio", Version: "companion-v1.19.0"},
	}
	got := hostChoices(lib, "simple_repeater", "repeater-v1.17.1")
	want := []string{"repeater-v1.19.0", "repeater-v1.17.1", "repeater-v1.9.0", "main"}
	if len(got) != len(want) {
		t.Fatalf("got %d builds, want %v", len(got), want)
	}
	for i, v := range want {
		if got[i]["version"] != v {
			t.Errorf("row %d is %v, want %s", i, got[i]["version"], v)
		}
	}
	if got[0]["newest"] != true || got[1]["current"] != true || got[3]["release"] != false {
		t.Errorf("flags wrong: %v", got)
	}
}

// A field node can run on an emulated board too: the newest build per board
// that boots, its own board first however it was spelled on import.
func TestBoardChoicesPutTheNodesOwnBoardFirst(t *testing.T) {
	lib := []state.FirmwareRow{
		{Role: "simple_repeater", Version: "v1.18.0", Board: "Heltec_v3", OnDisk: true},
		{Role: "simple_repeater", Version: "v1.19.0", Board: "Heltec_v3"},
		{Role: "simple_repeater", Version: "v1.19.0", Board: "RAK_4631"},
		{Role: "simple_repeater", Version: "v1.19.0", Board: "Station_G2"},
		{Role: "companion_radio_usb", Version: "v1.19.0", Board: "Heltec_v3"},
	}
	got := boardChoices(lib, "simple_repeater", "RAK4631", []string{"Heltec_v3", "RAK_4631"})
	if len(got) != 2 || got[0]["board"] != "RAK_4631" || got[0]["own"] != true || got[1]["version"] != "v1.19.0" {
		t.Errorf("got %v", got)
	}
}
