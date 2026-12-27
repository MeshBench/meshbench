package emulated

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The names PlatformIO gives the two files a board needs besides the
// application, written beside it by every ESP32 build.
const (
	espBootloaderFile = "bootloader.bin"
	espPartitionsFile = "partitions.bin"
)

// IsESPPart reports whether a file is one of those two: part of the build
// beside it, and nothing to import for itself.
func IsESPPart(path string) bool {
	name := filepath.Base(path)
	return name == espBootloaderFile || name == espPartitionsFile
}

// withParts is the facts of an ESP32 application read again as the whole flash
// it makes with the parts its build left beside it, where they are there.
func (f FileFacts) withParts(path string, data []byte) FileFacts {
	if f.Format != "bin" || f.Partitions || !strings.HasPrefix(f.Chip, "ESP32") {
		return f
	}
	flash := joinESPParts(path, data)
	if flash == nil {
		return f
	}
	whole := inspectBytes(flash, ".bin")
	whole.Joined = true
	whole.What = f.Chip + " application, with the bootloader and partition table beside it"
	return whole
}

// joinESPParts is the whole flash an ESP32 application belongs in, made from
// the bootloader and partition table its build left beside it, or nil where
// they are not there or are not for the same chip.
//
// It is what the build's own upload writes to a board. The application's
// address is the table's to say, since a build may move it.
func joinESPParts(path string, app []byte) []byte {
	if IsESPPart(path) {
		return nil
	}
	dir := filepath.Dir(path)
	boot, err := os.ReadFile(filepath.Join(dir, espBootloaderFile)) //nolint:gosec // beside the file somebody chose
	if err != nil || len(boot) < 16 || boot[0] != 0xE9 || !bytes.Equal(boot[12:14], app[12:14]) {
		return nil
	}
	table, err := os.ReadFile(filepath.Join(dir, espPartitionsFile)) //nolint:gosec // beside the file somebody chose
	if err != nil {
		return nil
	}
	bootAt := 0
	if chip := espChips[binary.LittleEndian.Uint16(boot[12:])]; chip == "ESP32" || chip == "ESP32-S2" {
		bootAt = 0x1000
	}
	appAt := firstAppPartition(table)
	if appAt < partitionTableOffset+len(table) || bootAt+len(boot) > partitionTableOffset {
		return nil
	}
	flash := bytes.Repeat([]byte{0xFF}, appAt+len(app))
	copy(flash[bootAt:], boot)
	copy(flash[partitionTableOffset:], table)
	copy(flash[appAt:], app)
	return flash
}

// firstAppPartition is where the first application partition starts, which is
// the one a bootloader starts when nothing says otherwise, or 0 for a table
// with none.
func firstAppPartition(table []byte) int {
	for off := 0; off+partitionEntrySize <= len(table); off += partitionEntrySize {
		e := table[off:]
		if e[0] != partitionMagic[0] || e[1] != partitionMagic[1] {
			break
		}
		if e[2] == 0 { // type 0 is an application
			return int(binary.LittleEndian.Uint32(e[4:8]))
		}
	}
	return 0
}

// WriteJoined writes the whole flash an application was inspected as, for a
// file whose facts say Joined.
func WriteJoined(src, dst string) error {
	app, err := os.ReadFile(src) //nolint:gosec // the file somebody chose to import
	if err != nil {
		return err
	}
	var flash []byte
	if len(app) >= 16 {
		flash = joinESPParts(src, app)
	}
	if flash == nil {
		return fmt.Errorf("%s has no %s and %s beside it for the same chip", src, espBootloaderFile, espPartitionsFile)
	}
	return os.WriteFile(dst, flash, 0o644) //nolint:gosec // a build in the library, read by the emulator
}
