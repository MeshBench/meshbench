package emulated

import (
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The original ESP32's fuses, as Espressif's QEMU keeps them: block 0's seven
// words and three blocks of eight. Two bits of block 0 and one in a register
// QEMU already sets spell the silicon's revision, with all three meaning 3
// (ESP32 Technical Reference Manual, eFuse Controller; ESP-IDF's
// efuse_hal_get_major_chip_version).
const (
	fuseFile       = "efuse.bin"
	fuseBytes      = (7 + 3*8) * 4
	fuseRevision1  = 1 << 15 // in word 3
	fuseRevision2  = 1 << 20 // in word 5
	fuseDriveQEMU  = "nvram.esp32.efuse"
	fuseRev1Offset = 3 * 4
	fuseRev2Offset = 5 * 4
)

// fuseArgs gives an original ESP32 the fuses of a revision 3 part. QEMU's are
// blank, which reads as revision 0, the silicon of 2016: Zephyr will not run
// on it, and no board MeshBench has a profile for carries it. The file stays
// with the node, because a fuse a firmware burns stays burnt.
func (e *EmulatedNode) fuseArgs() ([]string, error) {
	if e.Machine != "esp32" {
		return nil, nil
	}
	path := filepath.Join(e.Dir, fuseFile)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		fuses := make([]byte, fuseBytes)
		binary.LittleEndian.PutUint32(fuses[fuseRev1Offset:], fuseRevision1)
		binary.LittleEndian.PutUint32(fuses[fuseRev2Offset:], fuseRevision2)
		if err := os.WriteFile(path, fuses, 0o644); err != nil {
			return nil, err
		}
	}
	return []string{
		"-drive", "file=" + strings.ReplaceAll(path, ",", ",,") + ",if=none,format=raw,id=efuse",
		"-global", "driver=" + fuseDriveQEMU + ",property=drive,value=efuse",
	}, nil
}
