package emulated

// What a board holds beneath its application, kept with the board.
//
// A board's MBR, SoftDevice and bootloader stay on it when its application
// changes, and only an update that replaces them changes them: a firmware
// that brings its own bootloader installs it once, through the one the board
// had, and every later application goes in behind the new one. MeshBench
// built flash from the maker's bootloader file at every start, so a board
// given another bootloader had the maker's back the moment it was pinned to
// a new build. Kept per node rather than per build, so the bootloader is the
// board's and the application is the build's, as on copper.

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// The SoftDevice records its own size, which is where an application above it
// starts, and its firmware ID, at fixed offsets above the MBR. The magic says
// the block is there at all.
const (
	sdInfoMagic   = 0x51B1E5DB
	sdMagicAddr   = 0x3004
	sdSizeAddr    = 0x3008
	sdFWIDAddr    = 0x300C
	nrf52BoardEnd = 0x100000
)

// softDeviceNames are the firmware IDs Nordic publishes for the s140 builds a
// board is seen with, for saying which one it is. A SoftDevice not listed is
// named by its ID; nothing decides anything by name.
var softDeviceNames = map[uint16]string{
	0x00B6: "s140 6.1.1",
	0x0100: "s140 7.2.0",
	0x0123: "s140 7.3.0",
}

// SoftDevice is what a board's flash says about the SoftDevice in it.
type SoftDevice struct {
	// End is where an application above it starts.
	End  uint32
	FWID uint16
}

// Name is the SoftDevice in words.
func (s SoftDevice) Name() string {
	if n, ok := softDeviceNames[s.FWID]; ok {
		return n
	}
	return fmt.Sprintf("SoftDevice with firmware ID 0x%04X", s.FWID)
}

// softDeviceIn reads the SoftDevice's own record out of a flash image laid out
// from address zero.
func softDeviceIn(flash []byte) (SoftDevice, bool) {
	if len(flash) < sdFWIDAddr+2 || binary.LittleEndian.Uint32(flash[sdMagicAddr:]) != sdInfoMagic {
		return SoftDevice{}, false
	}
	return SoftDevice{
		End:  binary.LittleEndian.Uint32(flash[sdSizeAddr:]),
		FWID: binary.LittleEndian.Uint16(flash[sdFWIDAddr:]),
	}, true
}

// flatten lays regions out as a flash image from address zero, erased where
// nothing is written.
func flatten(regions []Region) []byte {
	flash := make([]byte, nrf52BoardEnd)
	for i := range flash {
		flash[i] = 0xFF
	}
	for _, r := range regions {
		if int(r.Addr) < len(flash) {
			copy(flash[r.Addr:], r.Data)
		}
	}
	return flash
}

var bootloaderName = regexp.MustCompile(`UF2 Bootloader [0-9][0-9A-Za-z.\-]*`)

// bootloaderIn names the bootloader in a flash image by what it says of
// itself, or describes it by a fingerprint when it says nothing.
func bootloaderIn(flash []byte) string {
	if len(flash) < nrf52BootSettings {
		return ""
	}
	// The code alone: the pages above it are records - the MBR's, the
	// settings and their backup - that change with every update.
	region := flash[nrf52BootloaderBase:nrf52MBRParams]
	if erased(region) {
		return ""
	}
	if m := bootloaderName.Find(region); m != nil {
		return string(m)
	}
	sum := sha256.Sum256(region)
	return fmt.Sprintf("a bootloader that does not name itself (%x)", sum[:4])
}

func erased(b []byte) bool {
	for _, v := range b {
		if v != 0xFF {
			return false
		}
	}
	return true
}

// keptBoard is the board's whole flash, then its UICR, as its bootloader last
// left them: kept per node, whichever build it runs.
func (e *EmulatedNode) keptBoard() string { return filepath.Join(e.Dir, "board.bin") }

// boardFlash is the kept board's flash, or nil when the board has never had
// its bootloader write to it.
func (e *EmulatedNode) boardFlash() []byte {
	b, err := os.ReadFile(e.keptBoard())
	if err != nil || len(b) < nrf52BoardEnd {
		return nil
	}
	return b
}

// boardFits reports whether the kept board can run an application starting at
// base: its SoftDevice ends exactly where the application begins.
func boardFits(flash []byte, base uint32) bool {
	sd, ok := softDeviceIn(flash)
	return ok && (base == 0 || sd.End == base)
}

// BootloaderState is what a board holds beneath its application, and where
// it came from.
type BootloaderState struct {
	Bootloader string `json:"bootloader"`
	SoftDevice string `json:"softdevice"`
	// From is "image" for an ESP32 build's own, "maker" for the board's own bootloader file, "update" for one
	// an update put on the board, "build" for one the pinned build brings
	// with it, or "none" when the board boots without one.
	From string `json:"from"`
	// Fits is false when the pinned build is linked for another SoftDevice,
	// which this board cannot run behind what it holds.
	Fits bool `json:"fits"`
	// Protocol is how the bootloader takes an update over the air: legacy
	// or secure DFU, or "" for none MeshBench speaks.
	Protocol DFUProtocol `json:"protocol"`
	Note     string      `json:"note"`
}

// BootloaderHeld says what the board holds beneath its application.
func (e *EmulatedNode) BootloaderHeld() BootloaderState {
	if e.Emulator == QEMU {
		return e.espBootloaderHeld()
	}
	st := e.bootloaderHeld()
	if e.updateUnfinished() {
		st.Note = "An update has cleared the board's firmware and nothing has followed it, so the board waits in its bootloader. Send it an application, or put the maker's bootloader back to run the pinned build again."
	}
	return st
}

func (e *EmulatedNode) bootloaderHeld() BootloaderState {
	base, _ := UF2Base(e.Image)
	if e.BuildBootloader {
		return e.buildBootloaderHeld(base)
	}
	if flash := e.boardFlash(); flash != nil {
		st := BootloaderState{Bootloader: bootloaderIn(flash), From: "update", Fits: boardFits(flash, base),
			Protocol: dfuProtocolIn(flash)}
		if sd, ok := softDeviceIn(flash); ok {
			st.SoftDevice = sd.Name()
		}
		if maker := e.makerFlash(); maker != nil && bootloaderIn(maker) == st.Bootloader {
			st.From = "maker"
		}
		if !st.Fits {
			st.Note = "The pinned build is linked for another SoftDevice, so it boots on its own until the board is given a bootloader for it."
		}
		return st
	}
	maker := e.makerFlash()
	if maker == nil {
		return BootloaderState{From: "none", Fits: true,
			Note: "This board boots without a bootloader: none has been fetched for it in Resources."}
	}
	st := BootloaderState{Bootloader: bootloaderIn(maker), From: "maker", Fits: boardFits(maker, base),
		Protocol: dfuProtocolIn(maker)}
	if sd, ok := softDeviceIn(maker); ok {
		st.SoftDevice = sd.Name()
	}
	if !st.Fits {
		st.Note = "The pinned build is linked for another SoftDevice than the maker's bootloader runs on, so it boots on its own, as on a board whose firmware installed its own bootloader."
	}
	return st
}

// makerFlash is the board's own bootloader file laid out as flash, or nil.
func (e *EmulatedNode) makerFlash() []byte {
	path := e.MakerBootloader
	if path == "" {
		path = e.BoardBootloader
	}
	if path == "" {
		return nil
	}
	regions, err := ReadIntelHex(path)
	if err != nil {
		return nil
	}
	return flatten(regions)
}

// forgetOtherBoard drops what is kept when this node was last another board: a
// T114 does not come with the bootloader a RAK 4631 had. A chip kept before the
// board was written beside it is taken as this one's.
func (e *EmulatedNode) forgetOtherBoard() error {
	mark := filepath.Join(e.Dir, "board.name")
	was, err := os.ReadFile(mark)
	if err == nil && string(was) == e.BoardName {
		return nil
	}
	if err == nil {
		if err := e.RestoreBootloader(); err != nil {
			return fmt.Errorf("firmware: clearing the last board's flash: %w", err)
		}
	}
	return os.WriteFile(mark, []byte(e.BoardName), 0o644)
}

// forgetOtherBootloader drops what is kept when the pinned build brings a
// bootloader other than the one the board was last given, so a developer's
// rebuilt bootloader is on the board as it would be programmed there. An update
// the board took since stays, while the build's own is the same.
func (e *EmulatedNode) forgetOtherBootloader() error {
	mark := filepath.Join(e.Dir, "board.boot")
	if !e.BuildBootloader {
		if err := os.Remove(mark); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	name := filepath.Base(e.BoardBootloader)
	if was, err := os.ReadFile(mark); err == nil && string(was) == name {
		return nil
	}
	if err := e.RestoreBootloader(); err != nil {
		return fmt.Errorf("firmware: clearing the last bootloader: %w", err)
	}
	return os.WriteFile(mark, []byte(name), 0o644)
}

// updateUnfinished reports a bootloader that erased this build's application
// for an update and has had no application since.
func (e *EmulatedNode) updateUnfinished() bool {
	flash, err := os.ReadFile(e.keptFlash())
	if err != nil || len(flash) != nrf52FlashBytes {
		return false
	}
	base, _ := UF2Base(e.Image)
	return base != 0 && erased(flash[base:base+0x1000])
}

// RestoreBootloader puts the maker's bootloader back, as reflashing the
// board's factory image does: the kept board and every build's whole-flash
// copy go, because each holds the bootloader an update installed. What the
// firmware stored is left alone. An ESP32 board gets its build's again.
func (e *EmulatedNode) RestoreBootloader() error {
	if e.Emulator == QEMU {
		return e.forgetESPBootloader()
	}
	kept, _ := filepath.Glob(filepath.Join(e.Dir, "flash-*.bin"))
	laid, _ := filepath.Glob(filepath.Join(e.Dir, "board_*.bin"))
	kept = append(kept, laid...)
	var errs []error
	for _, p := range append(kept, e.keptBoard()) {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// renodeKeepEnv tells the flash controller and the QSPI model where to keep
// what the board writes: its storage, each build's whole flash once a
// bootloader has written to it, the board beneath the application, and the
// external flash chip.
func (e *EmulatedNode) renodeKeepEnv() []string {
	env := []string{"MESHBENCH_FLASH_KEEP=" + e.keptStorage(),
		fmt.Sprintf("MESHBENCH_FLASH_KEEP_START=%d", e.storageStart()),
		"MESHBENCH_FLASH_KEEP_BOARD=" + e.keptBoard(),
		"MESHBENCH_FLASH_WEAR=" + e.wearPath("flash"), "MESHBENCH_QSPI_WEAR=" + e.wearPath("qspi")}
	if e.BoardBootloader != "" {
		env = append(env, "MESHBENCH_FLASH_KEEP_ALL="+e.keptFlash())
	}
	if e.QSPI != nil {
		env = append(env, "MESHBENCH_QSPI_KEEP="+e.keptQSPI())
	}
	return env
}

// boardRegions are the kept board's MBR and SoftDevice, its bootloader, and
// its UICR, written out for loading over what
// the image and the maker's file put there - or nothing, when the board has
// never been written by a bootloader or cannot run this image.
func (e *EmulatedNode) boardRegions() ([]flashRegion, error) {
	flash := e.boardFlash()
	if flash == nil {
		return nil, nil
	}
	base, _ := UF2Base(e.Image)
	sd, ok := softDeviceIn(flash)
	if !ok || !e.boardServes(flash, base) {
		return nil, nil
	}
	parts := []flashRegion{
		{addr: 0, data: flash[:sd.End]},
		// Up to, not including, the settings page: that records the build
		// the bootloader last committed, and the pinned one is laid with its
		// own.
		{addr: nrf52BootloaderBase, data: flash[nrf52BootloaderBase:nrf52BootSettings]},
	}
	if len(flash) >= nrf52BoardEnd+nrf52UICRBytes {
		parts = append(parts, flashRegion{addr: nrf52UICRBase, data: flash[nrf52BoardEnd : nrf52BoardEnd+nrf52UICRBytes]})
	}
	for i, r := range parts {
		path := filepath.Join(e.Dir, fmt.Sprintf("board_%08x.bin", r.addr))
		if err := os.WriteFile(path, r.data, 0o644); err != nil {
			return nil, fmt.Errorf("firmware: writing the board's kept flash: %w", err)
		}
		parts[i].path = path
	}
	return parts, nil
}
