package emulated

import (
	"strings"
	"testing"
)

// A board with no external flash gets none: the controller sits at an address
// every nRF52840 has, and a board that carries no chip must not answer as if it
// did.
func TestABoardWithoutFlashGetsNoQSPI(t *testing.T) {
	if got := qspiWiring(nil); got != "" {
		t.Fatalf("wired a chip nobody declared:\n%s", got)
	}
}

// The controller, its interrupt and the three pins Stage0 drives by hand all
// have to reach the model: the application finds the chip through the first two,
// and Stage0, which installs the update, only through the pins.
func TestTheFlashIsWiredForTheControllerAndForStage0(t *testing.T) {
	got := qspiWiring(&QSPIFlash{Part: "P25Q16H", SizeBytes: 2 << 20, JEDEC: 0x856015,
		SCK: 21, CSN: 25, IO0: 20, IO1: 24})
	for _, want := range []string{
		"MTD.NRF52840_QSPI @ sysbus 0x40029000",
		"IRQ -> nvic@41",
		"gpio: gpio0",
		"sizeBytes: 2097152",
		"jedecId: 8740885",
		"io1Pin: 24",
		"21 -> qspi@21",
		"25 -> qspi@25",
		"20 -> qspi@20",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	// IO1 is the chip's output. Wired from the port as well, the model would
	// hear its own answers as the host driving the line.
	if strings.Contains(got, "24 -> qspi@24") {
		t.Errorf("IO1 is wired into the model as an input:\n%s", got)
	}
}

// Kept per build, as internal storage is: a board reflashed with something
// else starts with blank flash rather than another build's staged image.
func TestTheKeptFlashIsNamedForTheBuild(t *testing.T) {
	dir := t.TempDir()
	a := (&EmulatedNode{Dir: dir, Image: "a.uf2"}).keptQSPI()
	b := (&EmulatedNode{Dir: dir, Image: "b.uf2"}).keptQSPI()
	if a == b {
		t.Fatalf("two builds share %s", a)
	}
	if !strings.HasPrefix(a, dir) {
		t.Fatalf("%s is outside the node's directory", a)
	}
}

func TestAPartIsBusyForItsOwnTimes(t *testing.T) {
	for part, want := range map[string]norTiming{
		"P25Q16H":     {8000, 2000},
		"W25Q16JV_IQ": {45000, 400},
		"never heard": {45000, 400},
	} {
		if got := norTimingOf(part); got != want {
			t.Errorf("%s: %+v, want %+v", part, got, want)
		}
	}
}
