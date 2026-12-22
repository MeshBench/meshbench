package emulated

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// Blank fuses are revision 0 silicon, which Zephyr refuses to run on, so
// ZephCore's T-Beam build stopped before it said its name.
func TestAnOriginalESP32IsRevisionThree(t *testing.T) {
	e := &EmulatedNode{Dir: t.TempDir(), Machine: "esp32"}
	args, err := e.fuseArgs()
	if err != nil || len(args) == 0 {
		t.Fatalf("%v, %v", args, err)
	}
	path := filepath.Join(e.Dir, fuseFile)
	fuses, err := os.ReadFile(path)
	if err != nil || len(fuses) != 124 {
		t.Fatalf("%d bytes of fuses, %v", len(fuses), err)
	}
	if binary.LittleEndian.Uint32(fuses[12:])>>15&1 != 1 || binary.LittleEndian.Uint32(fuses[20:])>>20&1 != 1 {
		t.Error("the revision bits are not set")
	}
	// A fuse the firmware burnt outlives a restart.
	fuses[60] = 0xA5
	if err := os.WriteFile(path, fuses, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.fuseArgs(); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(path); again[60] != 0xA5 {
		t.Error("a restart blew the fuses back to new")
	}
	s3 := &EmulatedNode{Dir: t.TempDir(), Machine: "esp32s3"}
	if args, _ := s3.fuseArgs(); args != nil {
		t.Errorf("an ESP32-S3 got the ESP32's fuses: %v", args)
	}
}
