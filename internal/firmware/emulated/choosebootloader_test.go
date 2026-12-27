package emulated

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// ownBuild is a build linked above SoftDevice 7.3.0 in a cache of the test's
// own, and the package of the bootloader it needs.
func ownBuild(t *testing.T, base uint32) (image, pkg string) {
	t.Helper()
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	t.Setenv("HOME", cache)
	image = filepath.Join(t.TempDir(), "app.uf2")
	if err := WriteUF2(image, base, []byte("application")); err != nil {
		t.Fatal(err)
	}
	return image, bootloaderPackage(t, 0x26000)
}

// Somebody's own build starts behind the bootloader they choose for it, from a
// package or from a .hex, and a rebuilt one replaces what the board kept.
func TestABuildStartsBehindTheBootloaderChosenForIt(t *testing.T) {
	image, pkg := ownBuild(t, 0x27000)
	dir := t.TempDir()
	e := &EmulatedNode{Emulator: Renode, Image: image, Dir: dir}
	if err := e.ChooseBootloader(pkg); err != nil {
		t.Fatal(err)
	}
	set := firmware.LoadBuildSettings(image)
	if !ChosenBootloader(set.Bootloader) || set.BootloaderSource != pkg {
		t.Fatalf("the build's settings say %+v", set)
	}
	e.BoardBootloader, e.BuildBootloader = set.BootloaderPath(), true
	if held := e.BootloaderHeld(); held.From != "build" || !held.Fits || held.SoftDevice != "s140 7.3.0" {
		t.Errorf("the board holds %+v", held)
	}
	fromHex, err := KeepBootloader(set.BootloaderPath(), image)
	if err != nil || !ChosenBootloader(fromHex) {
		t.Errorf("the same bootloader as a .hex: %q, %v", fromHex, err)
	}

	kept := filepath.Join(dir, "board.bin")
	keep := func() {
		t.Helper()
		if err := os.WriteFile(kept, []byte("the board"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := e.forgetOtherBootloader(); err != nil {
			t.Fatal(err)
		}
	}
	if keep(); fileExists(kept) {
		t.Error("a board that held another bootloader kept it")
	}
	if keep(); !fileExists(kept) {
		t.Error("an update taken on top of the build's own bootloader was lost")
	}

	if err := e.ChooseBootloader(""); err != nil {
		t.Fatal(err)
	}
	if set := firmware.LoadBuildSettings(image); !set.Zero() {
		t.Errorf("back on the maker's, the settings still say %+v", set)
	}
}

// A bootloader that could not start the build is refused with why, and the
// build keeps what it had.
func TestABootloaderThatCannotStartTheBuildIsRefused(t *testing.T) {
	image, pkg := ownBuild(t, 0x26000)
	bare := filepath.Join(t.TempDir(), "bare.hex")
	if err := writeIntelHex(bare, []Region{{Addr: nrf52BootloaderBase, Data: []byte("bootloader")}}); err != nil {
		t.Fatal(err)
	}
	for file, why := range map[string]string{
		pkg: "made for another", bare: "without its SoftDevice", image: "is not a bootloader file",
	} {
		if _, err := KeepBootloader(file, image); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v, want %q", filepath.Base(file), err, why)
		}
	}
	if _, err := KeepBootloader(pkg, bare); err == nil || !strings.Contains(err.Error(), "ESP32") {
		t.Errorf("a build that is not an nRF52's: %v", err)
	}
}

// A bootloader flashed onto a blank board is kept with the build flashed
// through it, and the maker's is not.
func TestAFlashedBootloaderIsKeptWithItsBuild(t *testing.T) {
	image, pkg := ownBuild(t, 0x27000)
	hex, err := WriteBuildBootloader(pkg, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if got, err := KeepInstalledBootloader(dir, "RAK_4631"); err != nil || got != "" {
		t.Errorf("a board nothing was flashed onto: %q, %v", got, err)
	}
	flash := (&EmulatedNode{BoardBootloader: hex}).makerFlash()
	if err := os.WriteFile(filepath.Join(dir, "board.bin"), append(flash, make([]byte, nrf52UICRBytes)...), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := KeepInstalledBootloader(dir, "RAK_4631")
	if err != nil || got == "" {
		t.Fatalf("kept %q, %v", got, err)
	}
	e := &EmulatedNode{Emulator: Renode, Image: image, Dir: t.TempDir(), BuildBootloader: true,
		BoardBootloader: firmware.BuildSettings{Bootloader: got}.BootloaderPath()}
	if held := e.BootloaderHeld(); !held.Fits || held.Protocol != DFUSecure {
		t.Errorf("a node given the build holds %+v", held)
	}
	if _, err := e.underApplication("7.x"); err != nil {
		t.Errorf("the kept bootloader does not lay: %v", err)
	}
}
