package emulated

import (
	"bytes"
	"fmt"
	"os"
)

// erasedSize is a blank board's flash: the largest any MeshCore ESP32 image
// declares in its header. The application stops when the chip is smaller
// than its header says - a Heltec V4 build asks for 16 MB, and an 8 MB chip
// asserted at boot - and accepts a larger one, so the largest starts every
// board's image.
const erasedSize = 16 << 20

// EraseKeeping gives a blank board its chip at dst: erased the first time,
// and kept after that, with whatever a flasher has written onto it - a
// board keeps its flash between power-ups. A chip made from a build before
// is erased, since the board was asked to be blank.
func EraseKeeping(dst string) error {
	stamp := dst + ".src"
	if have, err := os.ReadFile(stamp); err == nil && string(have) == "erased" {
		if st, err := os.Stat(dst); err == nil && st.Size() == erasedSize {
			return nil
		}
	}
	if err := os.WriteFile(dst, bytes.Repeat([]byte{0xff}, erasedSize), 0o644); err != nil {
		return err
	}
	return os.WriteFile(stamp, []byte("erased"), 0o644)
}

// downloadStrap is the emulator's strap setting that starts a chip in its
// ROM's download mode: GPIO0 low at reset, the BOOT button held.
func downloadStrap(machine string) []string {
	value := "0x0" // the S3 reads GPIO0 low as download, over UART or USB
	if machine == "esp32" {
		value = "0x0f" // UART_BOOT, as the original ESP32 decodes its straps
	}
	return []string{"-global", "driver=" + machine + ".gpio,property=strap_mode,value=" + value}
}

// CanBlank says whether a machine's ROM can be held in its download mode
// here.
func CanBlank(machine string) error {
	switch machine {
	case "esp32", "esp32s3":
		return nil
	}
	return fmt.Errorf("a %s board cannot be started blank in its bootloader here", machine)
}
