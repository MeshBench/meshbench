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
	"strings"
)

// blankRegions is a board out of the box: the MBR, the SoftDevice and the
// board's bootloader, with no application and the bootloader's settings
// page erased, so the bootloader finds nothing to start and waits for a
// flasher on its USB port.
func (e *EmulatedNode) blankRegions() (flashPlan, error) {
	if e.BoardBootloader == "" {
		return flashPlan{}, fmt.Errorf("firmware: a blank nRF52 board is its bootloader, and this one's has not been fetched - download it in Resources first")
	}
	return e.underApplication(bootloaderSoftDevice(e.BoardBootloader))
}

// underApplication is what sits below an application: the MBR, the
// SoftDevice, and the board's bootloader when it has been fetched.
//
// A maker's bootloader file is usually the whole factory image, MBR and
// SoftDevice included, and a board flashed from it holds exactly that
// SoftDevice. That matters to an update: its init packet names the SoftDevice
// it needs, and the bootloader refuses one that differs, so a XIAO's 7.3.0
// cannot be stood in for by the 7.2.0 Nordic still publishes. Only a file
// without one is paired with Nordic's download of the family it names.
func (e *EmulatedNode) underApplication(family string) (flashPlan, error) {
	var own []Region
	if e.BoardBootloader != "" {
		var err error
		if own, err = ReadIntelHex(e.BoardBootloader); err != nil {
			return flashPlan{}, err
		}
		if carriesSoftDevice(own) {
			mbr, err := e.mbrFor(own, bootloaderSoftDevice(e.BoardBootloader))
			if err != nil {
				return flashPlan{}, err
			}
			out := regionsWhere(own, func(flashRegion) bool { return true })
			out.parts = append(mbr, out.parts...)
			return out, nil
		}
	}
	hexPath := ""
	if e.SoftDeviceDir != "" && family != "" {
		hexPath = SoftDeviceHex(e.SoftDeviceDir, "s140", family)
	}
	if hexPath == "" {
		return flashPlan{}, fmt.Errorf("firmware: this board runs on SoftDevice s140 v%s, which has not been fetched - download it in Resources first", family)
	}
	sd, err := ReadIntelHex(hexPath)
	if err != nil {
		return flashPlan{}, err
	}
	out := regionsWhere(sd, func(flashRegion) bool { return true })
	// Only the bootloader's own pages and the UICR words that point the MBR
	// at it.
	out.parts = append(out.parts, regionsWhere(own, func(r flashRegion) bool {
		return r.addr >= nrf52BootloaderBase
	}).parts...)
	return out, nil
}

// carriesSoftDevice says whether a hex file lays anything between the MBR and
// the bootloader, where only a SoftDevice goes on a blank board.
func carriesSoftDevice(rs []Region) bool {
	for _, r := range rs {
		if r.Addr < nrf52BootloaderBase && r.Addr+uint32(len(r.Data)) > nrf52MBREnd {
			return true
		}
	}
	return false
}

// BootloaderSoftDeviceMissing is the SoftDevice a board's bootloader file
// needs beside it that has not been fetched, or "" when it carries its own or
// the one it names is here.
func BootloaderSoftDeviceMissing(path string) string {
	want := bootloaderSoftDevice(path)
	if want == "" || SoftDeviceHex(SoftDeviceDir(), "s140", want) != "" {
		return ""
	}
	if own, err := ReadIntelHex(path); err != nil || carriesSoftDevice(own) {
		return ""
	}
	return want
}

// regionsWhere is the regions of a hex file that keep says to lay.
func regionsWhere(rs []Region, keep func(flashRegion) bool) flashPlan {
	var out flashPlan
	for _, r := range rs {
		if f := (flashRegion{addr: r.Addr, data: r.Data}); keep(f) {
			out.parts = append(out.parts, f)
		}
	}
	return out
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
// nRF52840, nrf52MBREnd where the SoftDevice starts above Nordic's MBR,
// nrf52MBRParams the MBR's parameter page, which Nordic's Secure Bootloader
// also keeps its settings' backup in, nrf52BootSettings the page where a
// bootloader records what it flashed, and nrf52GPREGRET the retained
// register an application asks it for DFU by.
const (
	nrf52GPREGRET       = 0x4000051C
	nrf52MBREnd         = 0x1000
	nrf52BootloaderBase = 0xF4000
	nrf52MBRParams      = 0xFE000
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

// BootloaderFor is the board's bootloader to boot an image behind, or "" to
// boot the image on its own.
//
// "" where the image is linked for a different SoftDevice from the one the
// bootloader was built with. A bootloader and its SoftDevice are installed
// together, so a board holding that bootloader cannot be running that image:
// a firmware that wants another SoftDevice installs its own bootloader first,
// as mesh-rs does on a Heltec T114 (Heltec's HT-n5262 is built for s140 6.1.1,
// mesh-rs for 7.3.0 behind Nordic's Secure Bootloader). Pairing the two anyway
// gives a combination no real board is in, and the bootloader rightly refuses
// to start the application. Without a model of the firmware's own bootloader
// the faithful choice is the image alone, as for a board whose bootloader has
// not been fetched.
func BootloaderFor(board, image string) string {
	path := BootloaderHex(board)
	if path == "" || !strings.EqualFold(filepath.Ext(image), ".uf2") {
		return path
	}
	base, err := UF2Base(image)
	if err != nil {
		return path
	}
	want, known := softDeviceBase[base]
	have := bootloaderSoftDevice(path)
	if !known || have == "" || sameSoftDevice(have, want) {
		return path
	}
	return ""
}

// sameSoftDevice compares two of the spellings above, where "7.x" is any 7.
func sameSoftDevice(a, b string) bool {
	major := func(v string) string { return strings.SplitN(v, ".", 2)[0] }
	if strings.HasSuffix(a, ".x") || strings.HasSuffix(b, ".x") {
		return major(a) == major(b)
	}
	return a == b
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
	valid, size := binary.LittleEndian.Uint16(settings) == 0x01, binary.LittleEndian.Uint32(settings[8:])
	if held := heldSettings(flash); held != nil {
		valid = binary.LittleEndian.Uint32(held[ssBank0Code:]) == bankValidApp
		size = binary.LittleEndian.Uint32(held[ssBank0Size:])
	}
	if !valid || size == 0 {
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
