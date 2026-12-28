package emulated

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// espBoot is a bootloader with one segment, its checksum and its digest, as
// ESP-IDF builds one, for a chip and a flash size.
func espBoot(chip uint16, size byte, idf string) []byte {
	b := bytes.Repeat([]byte{0}, espHeaderBytes+8+64)
	b[0], b[1], b[2], b[3], b[23] = espMagic, 1, 2, size, 1
	binary.LittleEndian.PutUint16(b[12:], chip)
	binary.LittleEndian.PutUint32(b[espHeaderBytes+4:], 64)
	copy(b[espHeaderBytes+16:], idf)
	b = append(b, make([]byte, 16-len(b)%16)...)
	sum := sha256.Sum256(b)
	return append(b, sum[:]...)
}

func TestAnESP32BuildStartsBehindTheBootloaderChosenForIt(t *testing.T) {
	for _, c := range []struct {
		chip uint16
		at   int
	}{{9, 0}, {0, 0x1000}} {
		root := t.TempDir()
		t.Setenv("XDG_CACHE_HOME", root)
		t.Setenv("LOCALAPPDATA", root)
		image := filepath.Join(root, "build.bin")
		if err := WriteJoined(writeESPBuild(t, c.chip, 0x10000), image); err != nil {
			t.Fatal(err)
		}
		own := filepath.Join(root, "bootloader.bin")
		if err := os.WriteFile(own, espBoot(c.chip, 0x1F, "v5.3.1"), 0o644); err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		flash := filepath.Join(dir, "flash.bin")
		e := &EmulatedNode{Emulator: QEMU, Image: flash, Build: image, Dir: dir}
		start := func() []byte {
			t.Helper()
			if err := PadImageBehind(image, firmware.LoadBuildSettings(image).BootloaderPath(), flash); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(flash)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		was := start()
		if got := e.BootloaderHeld().From; got != "image" {
			t.Errorf("chip %d: a build with nothing chosen says %q", c.chip, got)
		}
		// What the firmware stored since is not touched by the change.
		const stored = 0x9000
		was[stored] = 0x42
		if err := os.WriteFile(flash, was, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := e.ChooseBootloader(own); err != nil {
			t.Fatal(err)
		}
		now := start()
		if held := e.BootloaderHeld(); held.From != "build" || held.Bootloader != "ESP-IDF v5.3.1" {
			t.Errorf("chip %d: held %+v", c.chip, held)
		}
		if now[stored] != 0x42 || !bytes.Equal(now[partitionTableOffset:], was[partitionTableOffset:]) {
			t.Errorf("chip %d: more than the bootloader changed", c.chip)
		}
		// The flash size is the board's, and the digest holds for it.
		if now[c.at+3] != was[c.at+3] {
			t.Errorf("chip %d: the bootloader kept its own flash size", c.chip)
		}
		n := len(espBoot(c.chip, 0, "")) - sha256.Size
		if sum := sha256.Sum256(now[c.at : c.at+n]); !bytes.Equal(sum[:], now[c.at+n:c.at+n+sha256.Size]) {
			t.Errorf("chip %d: the digest does not hold", c.chip)
		}
		// One flashed over USB since stays, until it is put back.
		copy(now[c.at+espHeaderBytes+16:], "v4.4.7")
		if err := os.WriteFile(flash, now, 0o644); err != nil {
			t.Fatal(err)
		}
		start()
		if got := e.BootloaderHeld().From; got != "update" {
			t.Errorf("chip %d: a flashed bootloader says %q", c.chip, got)
		}
		if err := e.RestoreBootloader(); err != nil {
			t.Fatal(err)
		}
		start()
		if got := e.BootloaderHeld().From; got != "build" {
			t.Errorf("chip %d: put back, it says %q", c.chip, got)
		}
		if err := e.ChooseBootloader(""); err != nil {
			t.Fatal(err)
		}
		if back := start(); !bytes.Equal(back, was) {
			t.Errorf("chip %d: the build's own bootloader did not come back", c.chip)
		}
	}
}

func TestAFileThatIsNoESP32BootloaderIsRefused(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", root)
	t.Setenv("LOCALAPPDATA", root)
	image := filepath.Join(root, "build.bin")
	if err := WriteJoined(writeESPBuild(t, 9, 0x10000), image); err != nil {
		t.Fatal(err)
	}
	whole, err := os.ReadFile(image)
	if err != nil {
		t.Fatal(err)
	}
	app := espBoot(9, 0x3F, "")
	binary.LittleEndian.PutUint32(app[espHeaderBytes+8:], espAppDescription)
	for name, c := range map[string]struct {
		b    []byte
		want string
	}{
		"other.bin":    {espBoot(0, 0x3F, ""), "a bootloader for ESP32, and this build is for ESP32-S3"},
		"firmware.bin": {app, "an application, not a bootloader"},
		"merged.bin":   {whole, "a whole flash image, not a bootloader"},
		"notes.bin":    {[]byte("hello"), "not an ESP32 bootloader"},
		"boot.hex":     {espBoot(9, 0x3F, ""), "not an ESP32 bootloader"},
		"big.bin":      {append(espBoot(9, 0x3F, ""), make([]byte, 0x8000)...), "too large"},
	} {
		file := filepath.Join(root, name)
		if err := os.WriteFile(file, c.b, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := KeepBootloader(file, image); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}
