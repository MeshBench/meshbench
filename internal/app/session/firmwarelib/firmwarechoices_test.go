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
	got := hostChoices(lib, "simple_repeater", "repeater-v1.17.1", true)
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
		{Role: "simple_repeater", Version: "v1.19.0", Board: "Heltec_v2"},
		{Role: "companion_radio_usb", Version: "v1.19.0", Board: "Heltec_v3"},
	}
	got := boardChoices(lib, "simple_repeater", "RAK4631", []string{"Heltec_v3", "RAK_4631"}, false)
	if len(got) != 2 || got[0]["board"] != "RAK_4631" || got[0]["own"] != true || got[1]["version"] != "v1.19.0" {
		t.Errorf("got %v", got)
	}
}

func TestOlderReleasesListEveryVersionNewestFirst(t *testing.T) {
	lib := []state.FirmwareRow{
		{Role: "simple_repeater", Version: "v1.9.0", Board: "Heltec_v3"},
		{Role: "simple_repeater", Version: "v1.19.0", Board: "Heltec_v3"},
		{Role: "simple_repeater", Version: "v1.17.1", Board: "Heltec_v3"},
	}
	if got := boardChoices(lib, "simple_repeater", "Heltec_v3", []string{"Heltec_v3"}, false); len(got) != 1 || got[0]["version"] != "v1.19.0" {
		t.Fatalf("newest only: %v", got)
	}
	got := boardChoices(lib, "simple_repeater", "Heltec_v3", []string{"Heltec_v3"}, true)
	var vs []any
	for _, r := range got {
		vs = append(vs, r["version"])
	}
	if len(vs) != 3 || vs[0] != "v1.19.0" || vs[1] != "v1.17.1" || vs[2] != "v1.9.0" {
		t.Fatalf("every release, newest first: %v", vs)
	}
}

func TestAReleaseNumberKeepsItsPatch(t *testing.T) {
	for in, want := range map[string]string{"repeater-v1.17.1": "v1.17.1", "room-server-v1.19.0": "v1.19.0", "v1.18.0": "v1.18.0", "main": "main", "my-v2-fix": "my-v2-fix"} {
		if got := releaseNumber(in); got != want {
			t.Errorf("releaseNumber(%q) = %q, want %q", in, got, want)
		}
	}
	if !newerVersion(releaseNumber("repeater-v1.17.1"), releaseNumber("repeater-v1.17.0")) {
		t.Error("v1.17.1 is not newer than v1.17.0")
	}
}
