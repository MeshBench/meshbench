package emulated

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// boardWith is a kept board: a SoftDevice record ending at sdEnd with the
// given firmware ID, a bootloader that names itself, and a UICR.
func boardWith(t *testing.T, dir string, sdEnd uint32, fwid uint16, bootloader string) {
	t.Helper()
	b := make([]byte, nrf52BoardEnd+nrf52UICRBytes)
	for i := range b {
		b[i] = 0xFF
	}
	binary.LittleEndian.PutUint32(b[sdMagicAddr:], sdInfoMagic)
	binary.LittleEndian.PutUint32(b[sdSizeAddr:], sdEnd)
	binary.LittleEndian.PutUint16(b[sdFWIDAddr:], fwid)
	copy(b[nrf52BootloaderBase+0x100:], bootloader)
	b[nrf52BootSettings] = 0x01 // a build the bootloader committed
	binary.LittleEndian.PutUint32(b[nrf52BoardEnd:], 0x000F4000)
	if err := os.WriteFile(filepath.Join(dir, "board.bin"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// A bootloader an update installed is the board's, not the build's: it is
// what the node says it holds, and what is laid beneath the pinned build.
func TestTheBoardKeepsTheBootloaderAnUpdateInstalled(t *testing.T) {
	dir := t.TempDir()
	boardWith(t, dir, 0x27000, 0x0123, "UF2 Bootloader 9.9.9")
	e := &EmulatedNode{Emulator: Renode, Dir: dir, Image: writeUF2(t, 0x27000)}
	st := e.BootloaderHeld()
	if st.Bootloader != "UF2 Bootloader 9.9.9" || st.SoftDevice != "s140 7.3.0" || st.From != "update" || !st.Fits {
		t.Fatalf("held = %+v", st)
	}
	parts, err := e.boardRegions()
	if err != nil {
		t.Fatal(err)
	}
	want := map[uint32]int{0: 0x27000, nrf52BootloaderBase: nrf52BootSettings - nrf52BootloaderBase, nrf52UICRBase: nrf52UICRBytes}
	if len(parts) != len(want) {
		t.Fatalf("laid %d regions, want %d", len(parts), len(want))
	}
	for _, p := range parts {
		if n, ok := want[p.addr]; !ok || len(p.data) != n || !fileExists(p.path) {
			t.Fatalf("region at 0x%X: %d bytes, want %d", p.addr, len(p.data), n)
		}
	}
}

// A build linked for another SoftDevice cannot run behind what the board
// holds, so the board is not laid beneath it and the node says why.
func TestABuildForAnotherSoftDeviceIsNotLaidOverTheKeptBoard(t *testing.T) {
	dir := t.TempDir()
	boardWith(t, dir, 0x26000, 0x00B6, "")
	e := &EmulatedNode{Emulator: Renode, Dir: dir, Image: writeUF2(t, 0x27000)}
	if st := e.BootloaderHeld(); st.Fits || st.Note == "" || st.SoftDevice != "s140 6.1.1" {
		t.Fatalf("held = %+v", st)
	}
	if parts, _ := e.boardRegions(); parts != nil {
		t.Fatalf("laid %d regions under a build that cannot run on them", len(parts))
	}
}

// A bootloader that gives no name is still told apart from another.
func TestABootloaderWithNoNameIsFingerprinted(t *testing.T) {
	dir := t.TempDir()
	boardWith(t, dir, 0x27000, 0x0123, "mesh-rs")
	got := (&EmulatedNode{Emulator: Renode, Dir: dir}).BootloaderHeld().Bootloader
	if got == "" || got == "mesh-rs" {
		t.Fatalf("bootloader = %q", got)
	}
}

// Putting the maker's back forgets what the update installed, in the board
// and in every build's whole flash, and leaves what the firmware stored.
func TestRestoringTheBootloaderForgetsWhatTheUpdateInstalled(t *testing.T) {
	dir := t.TempDir()
	boardWith(t, dir, 0x27000, 0x0123, "")
	for _, f := range []string{"flash-abc.bin", "storage-abc.bin"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte{1}, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	e := &EmulatedNode{Emulator: Renode, Dir: dir}
	if err := e.RestoreBootloader(); err != nil {
		t.Fatal(err)
	}
	if fileExists(filepath.Join(dir, "board.bin")) || fileExists(filepath.Join(dir, "flash-abc.bin")) {
		t.Fatal("the update's bootloader is still kept")
	}
	if !fileExists(filepath.Join(dir, "storage-abc.bin")) {
		t.Fatal("what the firmware stored went with it")
	}
	if st := e.BootloaderHeld(); st.From != "none" {
		t.Fatalf("held after restore = %+v", st)
	}
}
