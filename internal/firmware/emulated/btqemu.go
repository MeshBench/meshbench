package emulated

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

// bluetoothArgs gives an ESP32 board with a Bluetooth build its controller:
// the esp32-vhci device, told where the image's own controller entry points
// are so the emulator can send the board's calls to the workbench instead.
//
// A build published as a Bluetooth one whose controller cannot be found does
// not start, rather than starting into a controller that drives hardware
// nothing models. Any other build starts without Bluetooth, and is marked where
// it has a controller all the same.
//
// Called from Start, which holds e.mu.
func (e *EmulatedNode) bluetoothArgs(flash string) ([]string, error) {
	hci := e.HCI
	if hci == nil {
		return nil, nil
	}
	image, err := os.ReadFile(flash)
	if err != nil {
		return nil, err
	}
	hooks, err := btControllerHooks(image, e.Machine)
	if err != nil && !e.NeedsBluetooth {
		e.bluetoothUnknown = hasBluetoothController(image)
		_ = hci.Close()
		e.HCI = nil
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("emulated: %s's Bluetooth: %w", e.NodeName, err)
	}
	return []string{"-device", "esp32-vhci,path=" + strings.ReplaceAll(hci.Path(), ",", ",,") + ",hooks=" + hooks}, nil
}

// hasBluetoothController says whether an image has Espressif's controller
// linked in, by the names it gives itself in its own messages. Neither is in a
// build that leaves Bluetooth out.
func hasBluetoothController(image []byte) bool {
	return bytes.Contains(image, []byte("BTDM")) || bytes.Contains(image, []byte("BLE assert"))
}

// BluetoothUnknown says why nothing can connect to the board's Bluetooth where
// its build has some MeshBench does not know, and is empty otherwise.
func (e *EmulatedNode) BluetoothUnknown() string {
	if !e.bluetoothUnknown {
		return ""
	}
	return ErrNoBluetoothController.Error()
}
