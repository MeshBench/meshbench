package emulated

// Putting a board into its bootloader's update mode from the bench, as
// holding its DFU button does, whatever application it runs.
//
// Each bootloader reads a value in GPREGRET at reset that says "stay and take
// an update over the air", and which value is a property of the bootloader,
// not of the application: an application's own way in (MeshCore's `start
// ota`, another firmware's `dfu`) is its console's business, and MeshBench
// need not know any of them. Which protocol the bootloader speaks is read from
// its own image, by the service it offers.

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// DFUProtocol is the over-the-air update protocol a bootloader speaks.
type DFUProtocol string

const (
	// DFULegacy is Nordic's SDK 11 DFU, which the Adafruit bootloader and its
	// forks speak.
	DFULegacy DFUProtocol = "legacy"
	// DFUSecure is Nordic's Secure DFU, of SDK 12 onwards.
	DFUSecure DFUProtocol = "secure"
)

// The services' base UUIDs, least significant byte first, as they sit in a
// bootloader's image.
var (
	legacyDFUBase = []byte{0x23, 0xD1, 0xBC, 0xEA, 0x5F, 0x78, 0x23, 0x15, 0xDE, 0xEF, 0x12, 0x12}
	secureDFUBase = []byte{0x50, 0xEA, 0xDA, 0x30, 0x88, 0x83, 0xB8, 0x9F, 0x60, 0x4F, 0x15, 0xF3}
)

// The GPREGRET values each protocol's bootloaders read at reset as "take an
// update over the air": Adafruit's DFU_MAGIC_OTA_RESET, and the SDK's
// BOOTLOADER_DFU_START.
const (
	legacyOTAReset = 0xA8
	secureDFUStart = 0xB1
)

// dfuProtocolIn reads which protocol the bootloader in a flash image speaks.
func dfuProtocolIn(flash []byte) DFUProtocol {
	if len(flash) < nrf52BootSettings {
		return ""
	}
	region := flash[nrf52BootloaderBase:nrf52BootSettings]
	switch {
	case bytes.Contains(region, secureDFUBase):
		return DFUSecure
	case bytes.Contains(region, legacyDFUBase):
		return DFULegacy
	}
	return ""
}

// heldFlash is the board's flash beneath its application: what an update left
// there, else the maker's.
func (e *EmulatedNode) heldFlash() []byte {
	base, _ := UF2Base(e.Image)
	if flash := e.boardFlash(); flash != nil && (!e.BuildBootloader || e.boardServes(flash, base)) {
		return flash
	}
	return e.beneathFlash()
}

// UpdateProtocol says which protocol the board's bootloader takes an update
// over the air by, or "" when it has none MeshBench knows.
func (e *EmulatedNode) UpdateProtocol() DFUProtocol {
	return dfuProtocolIn(e.heldFlash())
}

// EnterUpdateMode resets the board into its bootloader's over-the-air update
// mode, through the same system reset the firmware itself would ask for.
func (e *EmulatedNode) EnterUpdateMode() error {
	var magic uint32
	switch e.UpdateProtocol() {
	case DFULegacy:
		magic = legacyOTAReset
	case DFUSecure:
		magic = secureDFUStart
	default:
		return errors.New("firmware: this board's bootloader offers no update over the air that MeshBench speaks")
	}
	if e.Emulator != Renode || e.renodeStdin == nil {
		return errors.New("firmware: the board is not running")
	}
	log := filepath.Join(e.Dir, emulatorLogName)
	before := fileSize(log)
	if _, err := fmt.Fprintf(e.renodeStdin, "sysbus WriteDoubleWord 0x%X 0x%X\nsysbus WriteDoubleWord 0x%X 0x%X\n",
		nrf52GPREGRET, magic, cortexAIRCR, aircrSysResetReq); err != nil {
		return err
	}
	return waitForReset(log, before, resetWait)
}

// resetWait is how long the emulator may take to act on a reset asked of it.
const resetWait = 30 * time.Second

// waitForReset returns once the emulator's log, past offset, records the
// platform resetting. The monitor runs what it is sent at its own pace, and a
// bootloader already waiting in update mode is advertising until the reset
// lands: connecting before then is connecting to a board about to go.
func waitForReset(log string, offset int64, limit time.Duration) error {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if f, err := os.Open(log); err == nil {
			tail, _ := io.ReadAll(io.NewSectionReader(f, offset, 1<<30))
			_ = f.Close()
			if bytes.Contains(tail, []byte("Resetting platform")) {
				return nil
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	return errors.New("firmware: the board did not reset into its bootloader")
}

func fileSize(path string) int64 {
	if st, err := os.Stat(path); err == nil {
		return st.Size()
	}
	return 0
}

// cortexAIRCR is the Cortex-M register a system reset is requested through,
// and aircrSysResetReq the write that requests it (VECTKEY with SYSRESETREQ).
const (
	cortexAIRCR      = 0xE000ED0C
	aircrSysResetReq = 0x05FA0004
)
