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

// touchMark is the file saying which build an nRF52 board had been given when a
// flasher last asked it for its bootloader.
const touchMark = "flash.touched"

// noteTouch records that a flasher is about to write to a board given build.
func noteTouch(name, build string) {
	_ = os.WriteFile(filepath.Join(firmware.NodeWorkDir(name), touchMark), []byte(build), 0o600) //nolint:gosec // a fixed name in the node's own work directory
}

// flashedAfterTouch says whether an nRF52 board given build was written to over
// its cable. Its flash is kept only once its bootloader has written to it, so
// one kept since the touch is what the flasher sent.
func flashedAfterTouch(name, build string) bool {
	dir := firmware.NodeWorkDir(name)
	mark := filepath.Join(dir, touchMark)
	was, err := os.ReadFile(mark)
	if err != nil || string(was) != build {
		return false
	}
	touched, err := os.Stat(mark)
	if err != nil {
		return false
	}
	kept, _ := filepath.Glob(filepath.Join(dir, "flash-*.bin"))
	for _, f := range kept {
		if st, err := os.Stat(f); err == nil && st.ModTime().After(touched.ModTime()) {
			return true
		}
	}
	return false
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
