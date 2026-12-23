package emulated

import (
	"io"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware/emulated/peripheral"
)

// The Heltec E213 and Wireless Paper booted and never transmitted: their
// display driver waits on the panel's busy line before the radio is started,
// and nothing ever moved it.
func TestAnEPaperPanelFinishes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.sock")
	bs, err := peripheral.ListenButtons(path)
	if err != nil {
		t.Skip(err)
	}
	defer func() { _ = bs.Close() }()
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	for end := time.Now().Add(5 * time.Second); !bs.Ready() && time.Now().Before(end); {
		time.Sleep(time.Millisecond)
	}
	e := &EmulatedNode{Buttons: bs, PanelBusy: 7}
	e.Advanced(100) // too soon
	e.Advanced(600)
	e.Advanced(700) // too soon after the last
	e.Advanced(1200)
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	got := make([]byte, 8*4)
	if _, err := io.ReadFull(c, got); err != nil {
		t.Fatalf("the line moved fewer than four times: %v", err)
	}
	for i, want := range []byte{0, 1, 0, 1} {
		if got[8*i+1] != 7 || got[8*i+2] != want {
			t.Errorf("move %d is pin %d to %d, want pin 7 to %d", i, got[8*i+1], got[8*i+2], want)
		}
	}
}
