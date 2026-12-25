//go:build !windows

package usbip

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheHostsPortIsFoundByTheDevicesSerial(t *testing.T) {
	dir := t.TempDir()
	was := serialByID
	serialByID = dir
	defer func() { serialByID = was }()
	port := filepath.Join(dir, "ttyUSB7")
	if err := os.WriteFile(port, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(port, filepath.Join(dir, "usb-MeshBench_CP210x_BLANK-HELTEC_V3-if00-port0")); err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(port)
	if got := (&Device{Serial: "BLANK-HELTEC_V3"}).OnHost(); got.Port != want {
		t.Errorf("found %q, want %q", got.Port, want)
	}
	if got := (&Device{Serial: "BLANK-T-BEAM"}).OnHost(); got.Port != "" {
		t.Errorf("another board's port was taken for this one's: %q", got.Port)
	}
}
