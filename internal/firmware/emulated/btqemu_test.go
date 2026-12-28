package emulated

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
)

// A build whose Bluetooth nothing here knows still runs, and says so; one with
// none says nothing.
func TestABuildWithUnknownBluetoothSaysSo(t *testing.T) {
	for text, unknown := range map[string]bool{"BLE assert: line %d": true, "BTDM_INIT": true, "a repeater": false} {
		dir, err := os.MkdirTemp("", "bt") // short enough for a socket's name
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.RemoveAll(dir) }()
		path := filepath.Join(dir, "flash.bin")
		if err := os.WriteFile(path, append(flashWith(t, btSet{}, 0), text...), 0o600); err != nil {
			t.Fatal(err)
		}
		hci, err := bluetooth.ListenHCI(filepath.Join(dir, "h.sock"), [6]byte{})
		if err != nil {
			t.Fatal(err)
		}
		e := &EmulatedNode{Machine: "esp32s3", HCI: hci}
		if args, err := e.bluetoothArgs(path); args != nil || err != nil {
			t.Errorf("%q: %v, %v", text, args, err)
		}
		if got := e.BluetoothUnknown() != ""; got != unknown {
			t.Errorf("%q: unknown %v", text, got)
		}
	}
}
