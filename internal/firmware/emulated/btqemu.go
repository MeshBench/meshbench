package emulated

import (
	"fmt"
	"os"
	"strings"
)

// bluetoothArgs gives an ESP32 board with a Bluetooth build its controller:
// the esp32-vhci device, told where the image's own controller entry points
// are so the emulator can send the board's calls to the workbench instead.
// An image whose controller cannot be found does not start, rather than
// starting into a controller that drives hardware nothing models.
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
	if err != nil {
		return nil, fmt.Errorf("emulated: %s's Bluetooth: %w", e.NodeName, err)
	}
	return []string{"-device", "esp32-vhci,path=" + strings.ReplaceAll(hci.Path(), ",", ",,") + ",hooks=" + hooks}, nil
}
