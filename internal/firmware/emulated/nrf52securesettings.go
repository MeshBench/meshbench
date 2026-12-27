package emulated

// The record Nordic's Secure Bootloader keeps of the application it may
// start, as `nrfutil settings generate` writes it for a board programmed over
// SWD: the build MeshBench lays in flash is that programming, and without the
// record the bootloader finds no application it trusts and waits in DFU mode.

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
)

// The settings page, version 2, as nRF5 SDK 15 to 17 lay it out. The backup
// copy sits on the MBR's parameter page, one page below, and a bootloader
// whose main copy fails its CRC restores from it.
const (
	secureSettingsVersion = 2
	secureSettingsBackup  = nrf52MBRParams

	ssCRC           = 0x000
	ssVersion       = 0x004
	ssBank0Size     = 0x018
	ssBank0CRC      = 0x01C
	ssBank0Code     = 0x020
	ssBank1Size     = 0x024
	ssWriteOffset   = 0x030
	ssProgress      = 0x038
	ssInitCommand   = 0x05C
	ssValidationCRC = 0x25C
	ssSDValidation  = 0x260
	ssAppValidation = 0x2A1
	ssValidationEnd = 0x323

	bankValidApp  = 0x01
	validateCRC32 = 0x01
)

// secureSettings is the bootloader's settings page with app recorded as a
// valid application at bank 0, built on the page the board already holds so
// its bootloader version, SoftDevice size and bonding stay as they are. A
// board whose page and backup are both unreadable gets a fresh one, as
// nrfutil writes it.
func secureSettings(beneath []byte, app []byte) []byte {
	page := heldSettings(beneath)
	if page == nil {
		page = make([]byte, 0x1000)
		for i := ssValidationEnd; i < len(page); i++ {
			page[i] = 0xFF
		}
		binary.LittleEndian.PutUint32(page[ssVersion:], secureSettingsVersion)
	}
	put := func(at int, v uint32) { binary.LittleEndian.PutUint32(page[at:], v) }
	sum := crc32.ChecksumIEEE(app)
	put(ssBank0Size, uint32(len(app)))
	put(ssBank0CRC, sum)
	put(ssBank0Code, bankValidApp)
	// Nothing staged in bank 1, no transfer half done, and no request to
	// stay in DFU mode, or the bootloader resumes that rather than starting
	// the application.
	clear(page[ssBank1Size:ssWriteOffset])
	put(ssWriteOffset, 0)
	clear(page[ssProgress:ssInitCommand])
	page[ssAppValidation] = validateCRC32
	clear(page[ssAppValidation+1 : ssAppValidation+65])
	put(ssAppValidation+1, sum)
	put(ssValidationCRC, crc32.ChecksumIEEE(page[ssSDValidation:ssValidationEnd]))
	put(ssCRC, crc32.ChecksumIEEE(page[ssVersion:ssInitCommand]))
	return page
}

// heldSettings is the board's settings page, or its backup when the main
// copy fails its CRC, or nil when neither is a version 2 record.
func heldSettings(flash []byte) []byte {
	if len(flash) < nrf52BootSettings+0x1000 {
		return nil
	}
	for _, at := range []int{nrf52BootSettings, secureSettingsBackup} {
		page := flash[at : at+0x1000]
		if binary.LittleEndian.Uint32(page[ssVersion:]) == secureSettingsVersion &&
			binary.LittleEndian.Uint32(page[ssCRC:]) == crc32.ChecksumIEEE(page[ssVersion:ssInitCommand]) {
			return append([]byte(nil), page...)
		}
	}
	return nil
}

// secureSettingsRegions is the settings page and its backup for the planned
// application, when the bootloader beneath it - the kept board's, or else the
// maker's - is a Secure Bootloader. Laid last, over the board's own pages.
func (e *EmulatedNode) secureSettingsRegions(plan flashPlan, boardLaid bool) ([]flashRegion, error) {
	// The whole flash kept for this build is the bootloader's own work, its
	// record included, and is laid over the image: what it holds is what it
	// took over the air, not the image.
	if plan.app == nil || fileExists(e.keptFlash()) {
		return nil, nil
	}
	beneath := e.beneathFlash()
	if boardLaid {
		beneath = e.boardFlash()
	}
	if beneath == nil || dfuProtocolIn(beneath) != DFUSecure {
		return nil, nil
	}
	page := secureSettings(beneath, plan.app)
	var out []flashRegion
	for _, at := range []uint32{secureSettingsBackup, nrf52BootSettings} {
		path := filepath.Join(e.Dir, fmt.Sprintf("settings_%08x.bin", at))
		if err := os.WriteFile(path, page, 0o644); err != nil {
			return nil, fmt.Errorf("firmware: writing the bootloader's settings: %w", err)
		}
		out = append(out, flashRegion{addr: at, data: page, path: path})
	}
	return out, nil
}

// laidFrom is the regions from base to the end of the last, as one image, with
// any gap between them erased.
func laidFrom(regions []Region, base uint32) []byte {
	end := base
	for _, r := range regions {
		end = max(end, r.Addr+uint32(len(r.Data)))
	}
	out := make([]byte, end-base)
	for i := range out {
		out[i] = 0xFF
	}
	for _, r := range regions {
		if r.Addr >= base {
			copy(out[r.Addr-base:], r.Data)
		}
	}
	return out
}
