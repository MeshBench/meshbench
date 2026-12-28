package emulated

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A node changed to another board does not start on the last one's bootloader,
// and the same board started again keeps its own.
func TestAnotherBoardDoesNotInheritTheKeptBootloader(t *testing.T) {
	dir := t.TempDir()
	rak := &EmulatedNode{Emulator: Renode, Dir: dir, BoardName: "RAK_4631"}
	boardWith(t, dir, 0x26000, 0x00B6, "")
	for range 2 {
		if err := rak.forgetOtherBoard(); err != nil {
			t.Fatal(err)
		}
		if !fileExists(rak.keptBoard()) {
			t.Fatal("the same board lost its bootloader")
		}
	}
	if err := (&EmulatedNode{Emulator: Renode, Dir: dir, BoardName: "Heltec_t114"}).forgetOtherBoard(); err != nil {
		t.Fatal(err)
	}
	if fileExists(rak.keptBoard()) {
		t.Fatal("a T114 kept the RAK 4631's bootloader")
	}
}

// An update cut off after the erase leaves a board with nothing to run, which
// is said, with the way back.
func TestAnUpdateCutOffPartWayIsSaid(t *testing.T) {
	dir := t.TempDir()
	image := filepath.Join(dir, "app.uf2")
	if err := os.WriteFile(image, uf2blk(0x26000, bytes.Repeat([]byte{7}, 256)), 0o644); err != nil {
		t.Fatal(err)
	}
	e := &EmulatedNode{Emulator: Renode, Dir: dir, Image: image}
	flash := bytes.Repeat([]byte{0xFF}, nrf52FlashBytes)
	write := func() {
		if err := os.WriteFile(e.keptFlash(), flash, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write()
	if note := e.BootloaderHeld().Note; !strings.Contains(note, "waits in its bootloader") {
		t.Fatalf("note = %q", note)
	}
	flash[0x26000] = 7
	write()
	if note := e.BootloaderHeld().Note; strings.Contains(note, "waits in its bootloader") {
		t.Fatalf("a board with firmware said %q", note)
	}
}
