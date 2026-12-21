package renode

import (
	"strings"
	"testing"
)

// Each controller's port starts on the device the board's own firmware drives
// from it, keyed by the pin that device's clock is soldered to.
func TestEachControllerStartsOnItsOwnDevice(t *testing.T) {
	got := Wires(0x4002F000, 19, 40, true)
	for _, want := range []string{
		"spiwires: SPI.MeshBenchSpiWires @ sysbus 0x4F003000",
		"radioport: SPI.MeshBenchSpiPort @ radiospi\n    controller: radiospi\n    wires: spiwires\n    home: 19",
		"secondport: SPI.MeshBenchSpiPort @ spi2\n    controller: spi2\n    wires: spiwires\n    home: 40",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the description does not say %q:\n%s", want, got)
		}
	}
}

// A clock pin nobody recorded puts the device past every real pin, so no
// firmware's PSEL can reach it from the wrong controller; a second controller
// with nothing of the board's on it has no home at all.
func TestAnUnrecordedPinIsNeverChosenByAFirmware(t *testing.T) {
	got := Wires(0x4002F000, 0, 0, false)
	if !strings.Contains(got, "home: 64") || !strings.Contains(got, "home: -1") {
		t.Errorf("unrecorded pins should sit past the part's pins and an empty controller at none:\n%s", got)
	}
	if RadioAt(0) < 64 || PanelAt(0) < 64 || RadioAt(0) == PanelAt(0) {
		t.Error("the unrecorded addresses must be distinct and past every pin")
	}
}

// A radio on the second controller leaves no separate controller to port.
func TestNoSecondPortWhereTheRadioIsOnIt(t *testing.T) {
	if strings.Contains(Wires(stockSPIBase, 19, 0, false), "secondport") {
		t.Error("the radio already owns spi2; a second port there would not load")
	}
}
