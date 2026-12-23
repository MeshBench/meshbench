package renode

import "fmt"

// The SPI devices hang off the pins they are wired to, not off a controller:
// tools/renode/peripherals/MeshBenchSpiWires.cs has the reasoning. Here is only
// where each one sits.
const (
	wiresName = "spiwires"
	wiresBase = 0x4F003000

	// Where a device goes when the board does not record its clock pin: past
	// every pin the part has, so it is only reached from its own controller.
	unrecordedRadio = 64
	unrecordedPanel = 65
)

// RadioPath is the radio's name in Renode's monitor.
const RadioPath = wiresName + ".lora"

// RadioAt is the radio's address on the wires: its SCK pin, where recorded.
func RadioAt(sck int) int { return wiredAt(sck, unrecordedRadio) }

// PanelAt is the colour panel's, the same way.
func PanelAt(sck int) int { return wiredAt(sck, unrecordedPanel) }

func wiredAt(sck, unrecorded int) int {
	if sck > 0 {
		return sck
	}
	return unrecorded
}

// Wires declares the wires and a port on each SPI controller a board has: the
// radio's, and the second one EasyDMASPI declares where that is a separate
// controller. Each port's home is the device the board's own firmware drives
// from it, so a firmware that writes nothing unexpected sees the arrangement
// the profile describes.
func Wires(radioBase uint32, radioSCK, panelSCK int, hasPanel bool) string {
	out := fmt.Sprintf("%s: SPI.MeshBenchSpiWires @ sysbus 0x%X\n\n", wiresName, wiresBase)
	out += port("radioport", "radiospi", RadioAt(radioSCK))
	if radioBase != stockSPIBase {
		home := -1
		if hasPanel {
			home = PanelAt(panelSCK)
		}
		out += port("secondport", stockSPIName, home)
	}
	// The two controllers I2C shares an address with. A firmware may drive the
	// radio from either of them.
	for _, shared := range []string{"twi0", "twi1"} {
		out += fmt.Sprintf("%s:\n    Wires: %s\n\n", shared, wiresName)
	}
	return out
}

func port(name, controller string, home int) string {
	return fmt.Sprintf(`%s: SPI.MeshBenchSpiPort @ %s
    controller: %s
    wires: %s
    home: %d

`, name, controller, controller, wiresName, home)
}
