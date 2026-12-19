package engine

import (
	"strings"
	"testing"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// An ESP32 board runs the BLE companion too, its controller played at HCI,
// so the build resolves to the board's Bluetooth image rather than a refusal,
// whichever way the node spells the role.
func TestESP32BoardRunsTheBLECompanion(t *testing.T) {
	for _, ref := range []scenario.FirmwareRef{
		{Role: scenario.RoleCompanionRadioBLE},
		{Role: scenario.RoleCompanionRadio, Transport: "ble"},
	} {
		n := scenario.Node{Name: "phone-side"}
		n.Firmware = ref
		n.Firmware.Board = "Heltec_v3"
		n.Firmware.Version = "v1.17.0"
		_, err := emulatedBackend(n, true, 4417)
		if err != nil && strings.Contains(strings.ToLower(err.Error()), "bluetooth") {
			t.Errorf("%+v: refused for its Bluetooth: %v", ref, err)
		}
	}
}

// On an nRF52 board the radio is modelled, Bluetooth included, so the same
// build is the one a workbench connects to as a phone would: it resolves to
// the board's Bluetooth image rather than a refusal.
func TestNRF52BoardRunsTheBLECompanion(t *testing.T) {
	board, err := hw.BoardByName("RAK_4631")
	if err != nil {
		t.Fatal(err)
	}
	n := scenario.Node{Name: "phone-side"}
	n.Firmware = scenario.FirmwareRef{Role: scenario.RoleCompanionRadioBLE, Board: "RAK_4631", Version: "v1.17.0"}
	img, err := BoardImageSpec(n, board)
	if err != nil {
		t.Fatalf("a BLE companion on a RAK4631 was refused: %v", err)
	}
	if img.Transport != "ble" || img.Format != "uf2" {
		t.Fatalf("resolved to %+v, want the ble transport as a uf2", img)
	}
}

// A node placed by kind and then given a board, with no role passed: the image
// is the kind's application, not an empty role. That was the start error
// "no RAK_4631 image for  v1.9.0".
func TestBoardImageTakesTheKindsRoleWhenNoneIsGiven(t *testing.T) {
	board, err := hw.BoardByName("RAK_4631")
	if err != nil {
		t.Fatal(err)
	}
	for kind, want := range map[scenario.Kind]string{
		scenario.SimpleRepeater: "simple_repeater",
		scenario.Companion:      "companion_radio",
		scenario.RoomServer:     "simple_room_server",
	} {
		n := scenario.Node{Name: "R3", Kind: kind}
		n.Firmware = scenario.FirmwareRef{Board: "RAK_4631", Version: "v1.9.0"}
		img, err := BoardImageSpec(n, board)
		if err != nil {
			t.Fatalf("%v: %v", kind, err)
		}
		if img.Role != want {
			t.Fatalf("%v looked up under role %q, want %q", kind, img.Role, want)
		}
	}
	n := scenario.Node{Name: "Ears", Kind: scenario.SDRObserver}
	n.Firmware = scenario.FirmwareRef{Board: "RAK_4631", Version: "v1.9.0"}
	if _, err := BoardImageSpec(n, board); err == nil || !strings.Contains(err.Error(), "no role") {
		t.Fatalf("a node with no role was not refused by name: %v", err)
	}
}
