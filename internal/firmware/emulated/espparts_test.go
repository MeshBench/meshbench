package emulated

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeESPBuild lays down what an ESP32 build leaves in its folder: the
// application, its bootloader, and a table putting the application at appAt.
func writeESPBuild(t *testing.T, chip uint16, appAt uint32) string {
	t.Helper()
	dir := t.TempDir()
	img := func(n int, fill byte) []byte {
		b := bytes.Repeat([]byte{fill}, n)
		b[0], b[3] = 0xE9, 0x3F
		binary.LittleEndian.PutUint16(b[12:], chip)
		return b
	}
	table := bytes.Repeat([]byte{0xFF}, 0xC00)
	for i, e := range []struct {
		kind byte
		at   uint32
	}{{1, 0x9000}, {0, appAt}, {0, appAt + 0x100000}} {
		row := table[i*partitionEntrySize:]
		row[0], row[1], row[2] = partitionMagic[0], partitionMagic[1], e.kind
		binary.LittleEndian.PutUint32(row[4:], e.at)
		binary.LittleEndian.PutUint32(row[8:], 0x1000)
	}
	for name, b := range map[string][]byte{"firmware.bin": img(0xA000, 0x11), espBootloaderFile: img(0x3000, 0x22), espPartitionsFile: table} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "firmware.bin")
}

func TestABuildsPartsAreJoinedIntoAWholeFlash(t *testing.T) {
	for _, c := range []struct {
		chip   uint16
		mcu    string
		bootAt int
		appAt  uint32
	}{{9, "ESP32-S3", 0, 0x10000}, {0, "ESP32", 0x1000, 0x20000}} {
		src := writeESPBuild(t, c.chip, c.appAt)
		f := InspectFile(src)
		if !f.Joined || f.Chip != c.mcu || f.WhyNotOn(c.mcu) != "" {
			t.Fatalf("%s: got %+v, %q", c.mcu, f, f.WhyNotOn(c.mcu))
		}
		dst := filepath.Join(t.TempDir(), "flash.bin")
		if err := WriteJoined(src, dst); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(dst)
		if b[c.bootAt] != 0xE9 || b[c.bootAt+1] != 0x22 || b[c.appAt] != 0xE9 || b[c.appAt+1] != 0x11 || !HasPartitionTable(b) || b[0x7FFF] != 0xFF {
			t.Fatalf("%s: a part is in the wrong place", c.mcu)
		}
	}
}

func TestPartsThatAreMissingOrForAnotherChipAreNotJoined(t *testing.T) {
	src := writeESPBuild(t, 9, 0x10000)
	boot := filepath.Join(filepath.Dir(src), espBootloaderFile)
	if f := InspectFile(boot); f.Joined {
		t.Error("the bootloader was joined to itself")
	}
	b, _ := os.ReadFile(boot)
	binary.LittleEndian.PutUint16(b[12:], 0)
	if err := os.WriteFile(boot, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if f := InspectFile(src); f.Joined {
		t.Error("an ESP32 bootloader was put under an ESP32-S3 application")
	}
	if err := os.Remove(boot); err != nil {
		t.Fatal(err)
	}
	if f := InspectFile(src); f.Joined || !strings.Contains(f.WhyNotOn("ESP32-S3"), "partition table") {
		t.Errorf("an application alone was not refused: %+v", f)
	}
	if err := WriteJoined(src, filepath.Join(t.TempDir(), "x.bin")); err == nil {
		t.Error("an application alone was written as a whole flash")
	}
}
