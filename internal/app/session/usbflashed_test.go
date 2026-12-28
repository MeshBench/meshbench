package session

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A board on the cable says what it runs: the build it was given until a
// flasher writes another, and the next build chosen for it after that.
func TestABoardSaysItWasFlashedOverItsCable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	dir := firmware.NodeWorkDir("T-Deck")
	write := func(file string, b []byte) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, file), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	flash := func(app byte) { write("flash.bin", bytes.Repeat([]byte{app}, appOffset+appHead)) }

	flash(1)
	write("flash.bin.src", []byte("stock"))
	before := appOnFlash(dir)
	noteFlash("T-Deck", before)
	if flashedOverUSB("T-Deck") {
		t.Fatal("a board only reset into its bootloader and back says it was flashed")
	}
	flash(2)
	noteFlash("T-Deck", before)
	if !flashedOverUSB("T-Deck") {
		t.Fatal("a board running what a flasher wrote still says it runs the build it was given")
	}
	write("flash.bin.src", []byte("another build"))
	if flashedOverUSB("T-Deck") {
		t.Fatal("a board given another build still says it was flashed over USB")
	}
}

// An nRF52 on the cable says it was flashed once its bootloader has written
// what a flasher sent, and stops saying it when it is given another build.
func TestAnNRF52SaysItWasFlashedOverItsCable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	dir := firmware.NodeWorkDir("Hill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	noteTouch("Hill", "v1.19.0 RAK_4631")
	if flashedAfterTouch("Hill", "v1.19.0 RAK_4631") {
		t.Fatal("a board only asked for its bootloader says it was flashed")
	}
	kept := filepath.Join(dir, "flash-0123.bin")
	if err := os.WriteFile(kept, []byte{1}, 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(kept, later, later); err != nil {
		t.Fatal(err)
	}
	if !flashedAfterTouch("Hill", "v1.19.0 RAK_4631") {
		t.Fatal("a board running what a flasher wrote still says it runs the build it was given")
	}
	if flashedAfterTouch("Hill", "v1.18.0 RAK_4631") {
		t.Fatal("a board given another build still says it was flashed over USB")
	}
}

// A running nRF52 goes on the cable as its own board, which is what lets a
// flasher write to it, as long as its bootloader is here to take the flash.
func TestARunningNRF52IsFlashableOnceItsBootloaderIsHere(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	b, err := hw.BoardByName("RAK_4631")
	if err != nil {
		t.Fatal(err)
	}
	s := &Sim{nodes: []scenario.Node{{Name: "Hill", Firmware: scenario.FirmwareRef{Board: b.Name}}}}
	if _, ok := s.flashableBoard("Hill"); ok {
		t.Fatal("a board with no bootloader on this computer is offered to a flasher")
	}
	dir := filepath.Join(firmware.BootloaderDir(), b.Name+"-0.4.4")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "boot.hex"), []byte(":00000001FF\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.flashableBoard("Hill"); !ok {
		t.Fatal("a running board with its bootloader here cannot be flashed over its cable")
	}
}
