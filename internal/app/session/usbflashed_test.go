package session

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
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
