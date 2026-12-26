package session

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// appHead is how much of an application says which build it is: its header
// and the descriptor behind it, which carries the digest of what was compiled.
const appHead = 0x120

// noteFlash records whether what a board starts from is still the build it
// was given. The mark is the stamp of that build, beside the flash, so choosing
// another build - which writes a fresh flash and another stamp - ends it.
func noteFlash(name string, before []byte) {
	dir := firmware.NodeWorkDir(name)
	after := appOnFlash(dir)
	if len(before) == 0 || len(after) == 0 || bytes.Equal(before, after) {
		return
	}
	if stamp, err := os.ReadFile(filepath.Join(dir, "flash.bin.src")); err == nil {
		_ = os.WriteFile(filepath.Join(dir, "flash.bin.usb"), stamp, 0o600) //nolint:gosec // a fixed name in the node's own work directory
	}
}

// flashedOverUSB says whether a board runs firmware written over its cable
// rather than the build it was given.
func flashedOverUSB(name string) bool {
	dir := firmware.NodeWorkDir(name)
	mark, err := os.ReadFile(filepath.Join(dir, "flash.bin.usb"))
	if err != nil {
		return false
	}
	stamp, err := os.ReadFile(filepath.Join(dir, "flash.bin.src"))
	return err == nil && bytes.Equal(mark, stamp)
}

// appOnFlash is the start of the application on a node's flash.
func appOnFlash(dir string) []byte {
	f, err := os.Open(filepath.Join(dir, "flash.bin"))
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, appHead)
	if _, err := f.ReadAt(head, appOffset); err != nil {
		return nil
	}
	return head
}
