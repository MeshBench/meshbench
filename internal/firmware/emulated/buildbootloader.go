package emulated

// The bootloader a build brings with it. A firmware linked for another
// SoftDevice, or for a bootloader of its own, has both installed before it on
// the real board, once, over the maker's. Its publisher ships them as an
// update package; here that package is laid in flash the way installing it
// would leave the board.

import (
	"archive/zip"
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The UICR words the MBR reads to find a bootloader and its own parameter
// page. A board has had both since its maker's bootloader went on.
const (
	nrf52UICRBootloader = 0x10001014
	nrf52UICRMBRParams  = 0x10001018
)

type bootloaderManifest struct {
	Manifest struct {
		Both *struct {
			Bin            string `json:"bin_file"`
			SoftDeviceSize int    `json:"sd_size"`
			BootloaderSize int    `json:"bl_size"`
		} `json:"softdevice_bootloader"`
	} `json:"manifest"`
}

// WriteBuildBootloader turns an update package carrying a SoftDevice and a
// bootloader into a .hex of what installing it leaves on a board, less the
// MBR, which an update never replaces. The file goes in dir, named for the
// package and for the SoftDevice in it, and its path is the answer.
func WriteBuildBootloader(pkg, dir string) (string, error) {
	z, err := zip.OpenReader(pkg)
	if err != nil {
		return "", fmt.Errorf("the bootloader package cannot be opened: %w", err)
	}
	defer func() { _ = z.Close() }()
	raw, err := packed(&z.Reader, "manifest.json")
	if err != nil {
		return "", err
	}
	var m bootloaderManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", fmt.Errorf("the bootloader package's manifest cannot be read: %w", err)
	}
	both := m.Manifest.Both
	if both == nil {
		return "", fmt.Errorf("the package does not carry a SoftDevice and a bootloader")
	}
	bin, err := packed(&z.Reader, both.Bin)
	if err != nil {
		return "", err
	}
	if both.SoftDeviceSize <= 0 || both.BootloaderSize <= 0 || both.SoftDeviceSize+both.BootloaderSize != len(bin) ||
		nrf52BootloaderBase+both.BootloaderSize > nrf52MBRParams {
		return "", fmt.Errorf("the bootloader package does not hold what its manifest says")
	}
	words := make([]byte, 8)
	binary.LittleEndian.PutUint32(words, nrf52BootloaderBase)
	binary.LittleEndian.PutUint32(words[4:], nrf52MBRParams)
	regions := []Region{
		{Addr: nrf52MBREnd, Data: bin[:both.SoftDeviceSize]},
		{Addr: nrf52BootloaderBase, Data: bin[both.SoftDeviceSize:]},
		{Addr: nrf52UICRBootloader, Data: words},
	}
	sd, ok := softDeviceIn(flatten(regions))
	if !ok {
		return "", fmt.Errorf("the SoftDevice in the bootloader package does not say which it is")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := strings.TrimSuffix(filepath.Base(pkg), filepath.Ext(pkg)) + "_" + strings.ReplaceAll(sd.Name(), " ", "_") + ".hex"
	out := filepath.Join(dir, name)
	return out, writeIntelHex(out, regions)
}

// writeIntelHex writes regions as Intel HEX, sixteen bytes to a line.
func writeIntelHex(path string, regions []Region) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	line := func(addr uint16, kind byte, data []byte) {
		rec := append([]byte{byte(len(data)), byte(addr >> 8), byte(addr), kind}, data...)
		var sum byte
		for _, b := range rec {
			sum += b
		}
		_, _ = fmt.Fprintf(w, ":%X%02X\n", rec, -sum)
	}
	for _, r := range regions {
		page := uint32(1<<32 - 1)
		for i := 0; i < len(r.Data); i += 16 {
			at := r.Addr + uint32(i)
			if at>>16 != page {
				page = at >> 16
				line(0, 0x04, []byte{byte(page >> 8), byte(page)})
			}
			line(uint16(at), 0x00, r.Data[i:min(i+16, len(r.Data))])
		}
	}
	line(0, 0x01, nil)
	if err := w.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// beneathFlash is what the pinned build starts on when no update has changed
// the board: the bootloader the build brings, or the maker's.
func (e *EmulatedNode) beneathFlash() []byte {
	if !e.BuildBootloader {
		return e.makerFlash()
	}
	regions, err := ReadIntelHex(e.BoardBootloader)
	if err != nil {
		return nil
	}
	return flatten(regions)
}

// boardServes reports whether the kept board can start the pinned build: the
// right SoftDevice and, for a build that brings its own bootloader, one that
// works the same way. That lets a newer one the build installed stay, and
// puts the build's own on a board that last held its maker's.
func (e *EmulatedNode) boardServes(flash []byte, base uint32) bool {
	return boardFits(flash, base) &&
		(!e.BuildBootloader || dfuProtocolIn(flash) == dfuProtocolIn(e.beneathFlash()))
}

// mbrFor is the MBR to lay under a bootloader file that carries a SoftDevice
// and no MBR, from Nordic's own download of that SoftDevice.
func (e *EmulatedNode) mbrFor(own []Region, family string) ([]flashRegion, error) {
	for _, r := range own {
		if r.Addr < nrf52MBREnd {
			return nil, nil
		}
	}
	hexPath := SoftDeviceHex(e.SoftDeviceDir, "s140", family)
	if e.SoftDeviceDir == "" || hexPath == "" {
		return nil, fmt.Errorf("firmware: this board starts from the MBR that comes with SoftDevice s140 v%s, which has not been fetched - download it in Resources first", family)
	}
	sd, err := ReadIntelHex(hexPath)
	if err != nil {
		return nil, err
	}
	mbr := flatten(sd)[:nrf52MBREnd]
	return []flashRegion{{addr: 0, data: mbr}}, nil
}

// buildBootloaderHeld says what is beneath a build that brings its own.
func (e *EmulatedNode) buildBootloaderHeld(base uint32) BootloaderState {
	flash := e.beneathFlash()
	if kept := e.boardFlash(); kept != nil && e.boardServes(kept, base) {
		flash = kept
	}
	st := BootloaderState{Bootloader: bootloaderIn(flash), From: "build", Fits: boardFits(flash, base),
		Protocol: dfuProtocolIn(flash),
		Note:     "The pinned build comes with this bootloader and SoftDevice, as its publisher has it installed on a real board before the build itself."}
	if sd, ok := softDeviceIn(flash); ok {
		st.SoftDevice = sd.Name()
	}
	return st
}
