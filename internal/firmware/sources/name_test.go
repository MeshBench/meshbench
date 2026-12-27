package sources

import "testing"

// Names as each source really publishes them, and what each must read as.
func TestEveryPublishersNamesAreRead(t *testing.T) {
	for _, c := range []struct {
		name                          string
		board, role, variant, version string
		merged                        bool
		runs                          Runs
	}{
		{"Heltec_v3_repeater-v1.19.0-a292187-merged.bin", "Heltec_v3", "simple_repeater", "", "v1.19.0", true, RunsEmulated},
		{"Heltec_v3_repeater-v1.19.0-r2-merged.bin", "Heltec_v3", "simple_repeater", "", "v1.19.0-r2", true, RunsEmulated},
		{"Heltec_v3_repeater-v1.19.0-r2.bin", "Heltec_v3", "simple_repeater", "", "v1.19.0-r2", false, RunsFlashOnly},
		{"Ebyte_EoRa-S3_Repeater-v1.19.0-dev.4-merged.bin", "Ebyte_EoRa-S3", "simple_repeater", "", "v1.19.0-dev.4", true, RunsEmulated},
		{"Heltec_v3_repeater_bridge_espnow-v1.19.0-r2-merged.bin", "Heltec_v3", "simple_repeater", "bridge_espnow", "v1.19.0-r2", true, RunsEmulated},
		{"RAK_4631_repeater-v1.19.0-r2.uf2", "RAK_4631", "simple_repeater", "", "v1.19.0-r2", false, RunsEmulated},
		{"GAT562_30S_Mesh_Kit_repeater_ota-v1.19.0-r2.bin", "GAT562_30S_Mesh_Kit", "simple_repeater", "ota", "v1.19.0-r2", false, RunsFlashOnly},
		{"Heltec_t114_repeater-PowerSaving17.1.6.uf2", "Heltec_t114", "simple_repeater", "", "PowerSaving17.1.6", false, RunsEmulated},
		{"Heltec_t114_companion_radio_ble-PowerSaving17.1.6.uf2", "Heltec_t114", "companion_radio", "ble", "PowerSaving17.1.6", false, RunsEmulated},
		{"Heltec_v3_companion_radio_ble-v1.19.0-r2-merged.bin", "Heltec_v3", "companion_radio", "ble", "v1.19.0-r2", true, RunsEmulated},
		{"Heltec_ct62_repeater-PowerSaving17.1.6-freshInstall-merged.bin", "Heltec_ct62", "simple_repeater", "", "PowerSaving17.1.6", true, RunsFlashOnly},
		{"Heltec_ct62_repeater-PowerSaving17.1.6-upgrade.bin", "Heltec_ct62", "simple_repeater", "", "PowerSaving17.1.6", false, RunsFlashOnly},
		{"LilyGo_TDeck_companion_radio_usb-v1.19.0-a292187-merged.bin", "LilyGo_TDeck", "companion_radio", "usb", "v1.19.0", true, RunsEmulated},
		{"Heltec_t114_room_server-PowerSaving17.1.6.uf2", "Heltec_t114", "simple_room_server", "", "PowerSaving17.1.6", false, RunsEmulated},
	} {
		b, ok := ParseName(c.name)
		if !ok {
			t.Errorf("%s: not read", c.name)
			continue
		}
		judge(&b)
		if b.Board != c.board || b.Role != c.role || b.Variant != c.variant || b.Version != c.version || b.Merged != c.merged || b.Runs != c.runs {
			t.Errorf("%s:\n got  %s %s %q %s merged=%v %s (%s)\n want %s %s %q %s merged=%v %s",
				c.name, b.Board, b.Role, b.Variant, b.Version, b.Merged, b.Runs, b.Why,
				c.board, c.role, c.variant, c.version, c.merged, c.runs)
		}
	}
}

// What is not a firmware image is not read as one.
func TestOtherFilesAreNotBuilds(t *testing.T) {
	for _, n := range []string{"RAK_4631_repeater-v1.19.0-r2.zip", "GAT562_30S_Mesh_Kit_repeater_ota-v1.19.0-r2-seed.zip", "version.json", "manifest-tdeck.json", "notes.bin"} {
		if b, ok := ParseName(n); ok {
			t.Errorf("%s read as %+v", n, b)
		}
	}
}

// A board known by another publisher's name is the same board; one that only
// looks alike is not.
func TestABoardIsMatchedByItsNamesNotItsLooks(t *testing.T) {
	for in, want := range map[string]string{"tdeck": "LilyGo_TDeck", "Heltec-V3": "Heltec_v3", "SenseCap_Solar": "SenseCap_Solar", "heltec-v4-tft": "", "crowpanel-35": "",
		"xiao_esp32s3": "Xiao_S3_WIO", "Xiao_S3": "Xiao_S3"} {
		if got := Device(in); got != want {
			t.Errorf("Device(%q) = %q, want %q", in, got, want)
		}
	}
}

// A Bluetooth companion keeps its transport in the role it is filed under, or
// a node running it would not have its board's Bluetooth wired.
func TestABluetoothCompanionIsFiledWithItsTransport(t *testing.T) {
	for variant, want := range map[string]string{"": "companion_radio", "ble": "companion_radio_ble", "usb": "companion_radio_usb"} {
		if got := (Build{Role: "companion_radio", Variant: variant}).LibraryRole(); got != want {
			t.Errorf("%q: %s, want %s", variant, got, want)
		}
	}
}

// PlatformIO calls every program for a computer the same, so the environment
// it was built in is the only thing that says which application it is.
func TestAProgramIsNamedByItsEnvironment(t *testing.T) {
	for path, want := range map[string]string{
		"build/linux_repeater_/program.bin":           "simple_repeater",
		"build/linux_room_server_/program.bin":        "simple_room_server",
		"build/linux_companion_radio_tcp/program.bin": "companion_radio",
	} {
		b, ok := NameOf(path)
		if !ok || b.Role != want {
			t.Errorf("%s read as %q (%v), want %q", path, b.Role, ok, want)
		}
	}
	if b, ok := NameOf("downloads/program.bin"); ok {
		t.Errorf("a program outside a build folder was read as %+v", b)
	}
}
