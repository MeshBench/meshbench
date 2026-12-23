package resource

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func driverRow(t *testing.T, d *USBDriver) Row {
	t.Helper()
	rows, err := d.List(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("one driver row wanted: %v, %v", rows, err)
	}
	return rows[0]
}

// The row says which of the three a Windows computer is at: nothing yet, an
// installer waiting to be run, or a driver that is in.
func TestTheUSBDriverRowSaysHowFarItHasGot(t *testing.T) {
	in := false
	d := &USBDriver{CacheDir: t.TempDir(), OS: "windows",
		Installed: func() (string, bool) { return filepath.Join("C:", "USBip", "usbip.exe"), in }}
	if r := driverRow(t, d); r.State != Available || !r.Fetchable {
		t.Errorf("nothing downloaded: %+v", r)
	}
	path, _ := d.Installer()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := driverRow(t, d); r.State != OnDisk {
		t.Errorf("downloaded and not installed: %+v", r)
	}
	in = true
	if r := driverRow(t, d); r.State != InUse || strings.Contains(r.Path, d.CacheDir) {
		t.Errorf("installed: %+v", r)
	}
}

// Linux has its own driver and a Mac can have none, so neither is offered one.
func TestOnlyWindowsIsOfferedTheUSBDriver(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		if rows, err := (&USBDriver{OS: goos}).List(context.Background()); err != nil || len(rows) != 0 {
			t.Errorf("%s: %v, %v", goos, rows, err)
		}
	}
}
