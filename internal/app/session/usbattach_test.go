package session

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/mesh/companion/usbip"
)

// Plugging a node in asked people to install their distribution's usbip
// package first. All that command does is ask the server for the device and
// hand the connection to the kernel.
func TestADeviceIsImportedWithoutTheUsbipCommand(t *testing.T) {
	srv, err := usbip.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Close() }()
	id := srv.Add(&usbip.Device{VID: 0x1209, PID: 1, Serial: "A", ToNode: func([]byte) error { return nil }})
	c, devid, speed, err := usbip.Import(context.Background(), srv.Addr(), id)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if devid == 0 || speed == 0 {
		t.Errorf("devid %d, speed %d: the kernel takes neither as none", devid, speed)
	}
	if _, _, _, err := usbip.Import(context.Background(), srv.Addr(), "9-9"); err == nil || !strings.Contains(err.Error(), "9-9") {
		t.Errorf("a device that is not there: %v", err)
	}
	if runtime.GOOS != "linux" {
		return
	}
	if out, err := attachHere(srv.Addr(), id); err == nil && out.run == nil {
		t.Error("nothing to run")
	} else if err != nil && strings.Contains(err.Error(), "install") {
		t.Errorf("still asks for something to be installed: %v", err)
	}
}

// The whole of it, against the real kernel: needs an administrator, so it runs
// only when asked, as root, on Linux.
func TestLiveAttachToThisKernel(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" || runtime.GOOS != "linux" || os.Geteuid() != 0 {
		t.Skip("set MESHBENCH_LIVE=1 and run as root on Linux")
	}
	srv, err := usbip.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Close() }()
	d := &usbip.Device{VID: pidCodesVID, PID: pidCodesPID, Maker: "MeshBench", Product: "MeshBench live test",
		Serial: "ATTACH1", ToNode: func([]byte) error { return nil }}
	id := srv.Add(d)
	if out, err := attachLinux(srv.Addr(), id, "env"); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		names, _ := filepath.Glob("/sys/bus/usb/devices/*/serial")
		for _, n := range names {
			if b, _ := os.ReadFile(n); strings.TrimSpace(string(b)) == "ATTACH1" { //nolint:gosec // a path out of sysfs
				return
			}
		}
	}
	t.Fatal("the kernel never listed the device")
}
