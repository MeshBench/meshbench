package emulated

// A board's own bootloader under the application: where it sits, the page it
// records an application in, and a board out of the box that is nothing
// else.

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// blankRegions is a board out of the box: the MBR, the SoftDevice and the
// board's bootloader, with no application and the bootloader's settings
// page erased, so the bootloader finds nothing to start and waits for a
// flasher on its USB port.
func (e *EmulatedNode) blankRegions() (flashPlan, error) {
	if e.BoardBootloader == "" {
		return flashPlan{}, fmt.Errorf("firmware: a blank nRF52 board is its bootloader, and this one's has not been fetched - download it in Resources first")
	}
	want := bootloaderSoftDevice(e.BoardBootloader)
	hexPath := ""
	if e.SoftDeviceDir != "" && want != "" {
		hexPath = SoftDeviceHex(e.SoftDeviceDir, "s140", want)
	}
	if hexPath == "" {
		return flashPlan{}, fmt.Errorf("firmware: this board's bootloader runs on SoftDevice s140 v%s, which has not been fetched - download it in Resources first", want)
	}
	var plan flashPlan
	for _, path := range []string{hexPath, e.BoardBootloader} {
		rs, err := ReadIntelHex(path)
		if err != nil {
			return flashPlan{}, err
		}
		for _, r := range rs {
			if path == hexPath || r.Addr >= nrf52BootloaderBase {
				plan.parts = append(plan.parts, flashRegion{addr: r.Addr, data: r.Data})
			}
		}
	}
	return plan, nil
}

// bootloaderSoftDevice is the SoftDevice family a bootloader file was built
// for, read from its name as the Adafruit builds spell it (..._s140_6.1.1.hex).
func bootloaderSoftDevice(path string) string {
	m := regexp.MustCompile(`s140_(\d+)\.(\d+)\.(\d+)`).FindStringSubmatch(filepath.Base(path))
	switch {
	case m == nil:
		return ""
	case m[1] == "7":
		return "7.x"
	}
	return m[1] + "." + m[2] + "." + m[3]
}

// nrf52BootloaderBase is where the Adafruit bootloader and its forks sit on an
// nRF52840, nrf52BootSettings the page where it records what it flashed, and
// nrf52GPREGRET the retained register an application asks it for DFU by.
const (
	nrf52GPREGRET       = 0x4000051C
	nrf52BootloaderBase = 0xF4000
	nrf52BootSettings   = 0xFF000
)

// appValid is the bootloader's settings page as it leaves it after flashing
// an application of size bytes from a .uf2: bank 0 holds a valid
// application, and a CRC of zero, which says none is checked. Without it the
// bootloader finds no application it trusts and waits in DFU mode for one.
func appValid(size uint32) flashRegion {
	page := make([]byte, 16)
	page[0] = 0x01 // bank_0: BANK_VALID_APP
	binary.LittleEndian.PutUint32(page[8:], size)
	return flashRegion{addr: nrf52BootSettings, data: page}
}

// BootloaderHex is the fetched bootloader for a board, or "" when there is
// none: the directory layout is the downloader's, one folder per board and
// version.
func BootloaderHex(board string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	found, err := filepath.Glob(filepath.Join(dir, "meshbench", "bootloader", board+"-*", "*.hex"))
	if err != nil || len(found) == 0 {
		return ""
	}
	sort.Strings(found)
	return found[len(found)-1]
}

// KeptApplication is the application a board's bootloader last committed to
// its flash, as the node's kept flash holds it, with the address it starts
// at: what a flasher wrote over the board's USB, or an update over the air.
// False where there is no kept flash, or its settings page says no valid
// application.
func KeptApplication(dir string) (uint32, []byte, bool) {
	found, _ := filepath.Glob(filepath.Join(dir, "flash-*.bin"))
	var flash []byte
	var newest int64
	for _, f := range found {
		if st, err := os.Stat(f); err == nil && st.ModTime().UnixNano() > newest {
			if b, err := os.ReadFile(f); err == nil && len(b) == nrf52FlashBytes {
				flash, newest = b, st.ModTime().UnixNano()
			}
		}
	}
	if flash == nil {
		return 0, nil, false
	}
	settings := flash[nrf52BootSettings:]
	size := binary.LittleEndian.Uint32(settings[8:])
	if binary.LittleEndian.Uint16(settings) != 0x01 || size == 0 {
		return 0, nil, false
	}
	// The application starts where the SoftDevice ends, which is the base
	// its build was linked at: the one whose vector table holds a stack in
	// RAM and an entry above it.
	for base := range softDeviceBase {
		sp := binary.LittleEndian.Uint32(flash[base:])
		entry := binary.LittleEndian.Uint32(flash[base+4:])
		if sp&0xFFF00000 == 0x20000000 && entry > base && entry < base+size &&
			int(base+size) <= nrf52BootloaderBase {
			return base, flash[base : base+size], true
		}
	}
	return 0, nil, false
}
