package emulated

import (
	"fmt"
	"strings"
)

// Converted reports whether a board image in this form is stored as a UF2
// when it is imported: Intel HEX and ELF images are, so each is laid in flash
// the way a published build is.
func (f FileFacts) Converted() bool { return !f.Host && (f.Format == "hex" || f.Format == "elf") }

// WhyNotOn is why a file will not start on a board with the given MCU, or ""
// where it will. The same tests the boot makes, asked when the file is chosen,
// so a build that cannot run is turned away with its reason rather than
// imported and found out at the next start.
func (f FileFacts) WhyNotOn(mcu string) string {
	nrf := strings.HasPrefix(mcu, "nRF52")
	switch {
	case f.Format == "unknown":
		return f.What
	case f.Host:
		return "a program for a computer, not an image for a board"
	case f.Format == "zip":
		return "an update package, which a running board takes over Bluetooth (Update over Bluetooth) rather than a build to start from"
	case f.Chip == "Xtensa":
		return f.What
	}
	if nrf {
		return f.whyNotNRF(mcu)
	}
	switch {
	case f.Chip != mcu && !strings.HasPrefix(f.Chip, "ESP32"):
		return fmt.Sprintf("built for %s, and this is an %s board", f.Chip, mcu)
	case f.Chip != mcu && f.Chip != anyESP32:
		return fmt.Sprintf("an %s image, and this is an %s board", f.Chip, mcu)
	case f.Format != "bin":
		return "an ESP32 board starts from a whole flash image (.bin), and this is a ." + f.Format
	case !f.Partitions:
		return "the application on its own, with no partition table: the release publishes the whole flash beside it, named -merged.bin or .factory.bin, and a build of your own runs with its bootloader.bin and partitions.bin beside it"
	}
	return ""
}

func (f FileFacts) whyNotNRF(mcu string) string {
	if f.Chip != mcu && f.Chip != "ARM Cortex-M" {
		return fmt.Sprintf("built for %s, and this is an %s board", f.Chip, mcu)
	}
	if f.Image > nrfFlashBytes {
		return fmt.Sprintf("spans %s, more than the %s's 1024 kB of flash", kB(f.Image), mcu)
	}
	if _, ok := softDeviceBase[f.Base]; !ok && f.Base != 0 {
		return fmt.Sprintf("starts at 0x%X, which is neither the start of flash nor above a SoftDevice MeshBench has (0x26000 for s140 6.1.1, 0x27000 for 7.x)", f.Base)
	}
	return ""
}
