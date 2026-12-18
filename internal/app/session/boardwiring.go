package session

import (
	"fmt"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
)

// usbIdentity is what a host sees when a board is plugged in: the USB serial
// chip between the socket and the processor, and that chip's ids. The same
// answer the blank board is plugged in under and the board view shows, so the
// two cannot come to disagree.
func usbIdentity(b hw.Board) (chip string, vid, pid uint16, ok bool) {
	switch {
	case b.QEMU != nil && b.QEMU.USBBridge == "CP2102":
		return "CP2102 USB-to-UART bridge", 0x10C4, 0xEA60, true
	case b.QEMU != nil && b.QEMU.USBBridge == "CH9102":
		return "CH9102 USB-to-UART bridge", 0x1A86, 0x55D4, true
	case b.QEMU != nil && b.QEMU.ConsoleOnUSB && b.QEMU.Machine == "esp32s3":
		return "the ESP32-S3's own USB Serial/JTAG", 0x303A, 0x1001, true
	case b.Renode != nil && b.Renode.BootloaderVID != 0:
		return "the nRF52840's own USB port", b.Renode.BootloaderVID, b.Renode.BootloaderPID, true
	}
	return "", 0, 0, false
}

// boardWiring is how a board is put together, as its profile records it: the
// USB side a host and a flasher meet, where the firmware's Serial goes, and
// what the radio hangs off.
func boardWiring(b hw.Board) map[string]any {
	w := map[string]any{}
	if chip, vid, pid, ok := usbIdentity(b); ok {
		id := fmt.Sprintf("%04x:%04x", vid, pid)
		w["usb_chip"], w["usb_id"] = chip, id
		w["reset"] = "DTR and RTS reach EN and GPIO0: RTS high with DTR low holds the chip in reset, DTR high holds GPIO0 low, so a flasher can reset it into its bootloader"
		if b.Renode != nil {
			w["reset"] = "the 1200-baud touch: a flasher opens the port at 1200 baud and closes it, and the board restarts into its bootloader, which is on the USB port as " + id
		}
	}
	if q := b.QEMU; q != nil {
		w["emulator"] = "QEMU, " + q.Machine
		switch {
		case q.ConsoleOnUSB:
			w["serial"] = "the USB port, the chip's own"
		case q.USBBridge != "":
			w["serial"] = "UART0, and out of the USB port through the " + q.USBBridge
		default:
			w["serial"] = "UART0"
		}
		w["radio"] = fmt.Sprintf("SPI%d, NSS %d, BUSY %d, DIO1 %d", q.SPI, q.NSS, q.Busy, q.DIO1)
		if q.PSRAMMB > 0 {
			kind := "quad"
			if q.PSRAMOctal {
				kind = "octal"
			}
			w["psram"] = fmt.Sprintf("%d MB, %s", q.PSRAMMB, kind)
		}
	}
	if b.Renode != nil {
		w["emulator"] = "Renode, nRF52840"
		w["serial"] = "the USB port"
	}
	return w
}
