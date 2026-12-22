package firmware

import (
	"strings"
	"sync"
	"testing"
	"time"
)

type typed struct {
	mu sync.Mutex
	s  string
}

func (t *typed) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.s += string(p)
	return len(p), nil
}

func (t *typed) wait(tb testing.TB, want string) {
	tb.Helper()
	for i := 0; i < 200; i++ {
		t.mu.Lock()
		got := t.s
		t.mu.Unlock()
		if got == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	tb.Fatalf("typed %q, want %q", t.s, want)
}

func gated(t *testing.T) (*Bridge, *typed) {
	t.Helper()
	b, err := Listen("127.0.0.1:0", "Board")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })
	in := &typed{}
	b.consoleIn = in
	b.holdUntilEcho()
	return b, in
}

// A board still starting is typed a few characters and no more, whatever its
// boot messages say, and gets the rest in order once it echoes them.
func TestSettingsWaitForTheBoardToEcho(t *testing.T) {
	b, in := gated(t)
	for _, cmd := range []string{"set name Ridgeback", "set lat 56.2"} {
		if err := b.TypeLine(cmd); err != nil {
			t.Fatal(err)
		}
	}
	b.writeConsole([]byte("*** Booting Zephyr OS build ***\r\n"))
	in.wait(t, "set name")
	b.writeConsole([]byte("set "))
	b.writeConsole([]byte("name"))
	in.wait(t, "set name Ridgeback\r\nset lat 56.2\r\n")
	for i := 0; i < 200 && b.gateShut(); i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if err := b.TypeLine("ver"); err != nil {
		t.Fatal(err)
	}
	in.wait(t, "set name Ridgeback\r\nset lat 56.2\r\nver\r\n")
}

// A console of binary records echoes nothing and takes frames, so its first
// record opens the gate and every line goes as one.
func TestAFramedConsoleGetsItsHeldLinesAsFrames(t *testing.T) {
	b, in := gated(t)
	_ = b.TypeLine("set name Ridgeback")
	_ = b.TypeLine("ver")
	b.writeConsole([]byte{0xFF, 0x00, 0x01})
	in.wait(t, "set name"+string(frameLine("set name Ridgeback"))+string(frameLine("ver")))
	if strings.Contains(in.s, "\r\n") {
		t.Errorf("typed text at a framed console: %q", in.s)
	}
}

func (b *Bridge) gateShut() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.gate != nil
}
