package usbip

import (
	"bytes"
	"os"
	"testing"
	"time"
)

// TestLiveEcho serves an echo device for a real USB/IP client to attach:
// set MESHBENCH_USBIP_LIVE to the address and run it, then attach 1-1 with
// `usbip attach`. What is typed on the resulting port comes back in capitals.
// Skipped otherwise, because it needs an operating system to attach to.
func TestLiveEcho(t *testing.T) {
	addr := os.Getenv("MESHBENCH_USBIP_LIVE")
	if addr == "" {
		t.Skip("set MESHBENCH_USBIP_LIVE=127.0.0.1:3240 to serve an echo device")
	}
	srv, err := Listen(addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Close() }()
	d := &Device{VID: 0x1209, PID: 0x0001, Maker: "MeshBench", Product: "MeshBench echo", Serial: "ECHO1"}
	d.ToNode = func(b []byte) error { _, err := d.Write(bytes.ToUpper(b)); return err }
	d.Lines = func(dtr, rts bool) { t.Logf("lines: dtr=%v rts=%v", dtr, rts) }
	d.Baud = func(b uint32) { t.Logf("baud %d", b) }
	t.Logf("serving %s on %s", srv.Add(d), srv.Addr())
	time.Sleep(4 * time.Minute)
}
