package bluetooth

import (
	"testing"
	"time"
)

// A companion over Bluetooth answered one thing in ten seconds: the bench
// asked seventeen at once, and the board keeps four.
func TestACompanionIsAskedOneThingAtATime(t *testing.T) {
	wrote := make(chan byte, 8)
	s := &SerialService{write: func(f []byte) error { wrote <- f[0]; return nil }}
	if err := s.Type([]byte{'<', 1, 0, 10, '<', 1, 0, 11, '<', 1, 0, 12}); err != nil {
		t.Fatal(err)
	}
	next := func(want byte) {
		t.Helper()
		select {
		case got := <-wrote:
			if got != want {
				t.Fatalf("wrote %d, want %d", got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("%d was never written", want)
		}
	}
	still := func(why string) {
		t.Helper()
		select {
		case got := <-wrote:
			t.Fatalf("wrote %d %s", got, why)
		case <-time.After(50 * time.Millisecond):
		}
	}
	next(10)
	still("before the first was answered")
	s.notified([]byte{0x83})
	still("on news nobody asked for")
	s.notified([]byte{2})
	s.notified([]byte{3})
	still("part way through a contact list")
	s.notified([]byte{4})
	next(11)
	s.notified([]byte{0})
	next(12)
}
