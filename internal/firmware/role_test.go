package firmware_test

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// The release assets' short names name the application every build here is
// keyed on, and a role that is already an application's, or nobody's, is left
// as it was given.
func TestAShortRoleNamesItsApplication(t *testing.T) {
	for in, want := range map[string]string{
		"repeater":             "simple_repeater",
		"room-server":          "simple_room_server",
		"room_server":          "simple_room_server",
		"companion":            "companion_radio",
		"simple_repeater":      "simple_repeater",
		"companion_radio_usb":  "companion_radio_usb",
		"companion_radio_wifi": "companion_radio_wifi",
		"":                     "",
	} {
		if got := firmware.CanonicalRole(in); got != want {
			t.Errorf("CanonicalRole(%q) = %q, want %q", in, got, want)
		}
	}
}

// A build imported under a short name before imports were normalised is
// still listed under its application, so a pin made the way every verb now
// makes it finds the file that is already there.
func TestABuildImportedUnderAShortNameIsListedUnderItsApplication(t *testing.T) {
	cache := t.TempDir()
	write(t, cache, "board/Heltec_v3/repeater@obs.bin", "image")

	got := firmware.ListInstalled(cache)
	if len(got) != 1 || got[0].Role != "simple_repeater" || got[0].Version != "obs" {
		t.Fatalf("listed %+v, want one simple_repeater build labelled obs", got)
	}
}
