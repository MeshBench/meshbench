package session

import (
	"testing"
	"time"
)

// A flasher's 1200-baud touch restarts an nRF52 into its bootloader, and only
// that: a port opened and closed at any other rate is somebody using it.
func TestOnlyThe1200BaudTouchRestartsIntoTheBootloader(t *testing.T) {
	got := make(chan bool, 4)
	tc := &touch{restart: func(download bool) { got <- download }}
	tc.baud(115200)
	tc.lines(true, true)
	tc.lines(false, false)
	select {
	case <-got:
		t.Fatal("closing the port at 115200 baud restarted the board")
	case <-time.After(50 * time.Millisecond):
	}
	tc.baud(1200)
	tc.lines(true, true)
	tc.lines(false, false)
	select {
	case download := <-got:
		if !download {
			t.Fatal("the touch restarted the board, but not into its bootloader")
		}
	case <-time.After(time.Second):
		t.Fatal("the touch did not restart the board")
	}
}
