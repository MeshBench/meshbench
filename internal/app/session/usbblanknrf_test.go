package session

import (
	"testing"
	"time"
)

// A flasher's 1200-baud touch is passed to the board, and only that: a port
// opened and closed at any other rate is somebody using it.
func TestOnlyThe1200BaudTouchIsPassedToTheBoard(t *testing.T) {
	got := make(chan struct{}, 4)
	tc := &touch{send: func() { got <- struct{}{} }}
	tc.baud(115200)
	tc.lines(true, true)
	tc.lines(false, false)
	select {
	case <-got:
		t.Fatal("closing the port at 115200 baud was taken for a touch")
	case <-time.After(50 * time.Millisecond):
	}
	tc.baud(1200)
	tc.lines(true, true)
	tc.lines(false, false)
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("the touch was not passed on")
	}
}
