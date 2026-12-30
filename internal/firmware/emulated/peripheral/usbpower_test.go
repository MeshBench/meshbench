package peripheral

import (
	"io"
	"net"
	"strconv"
	"testing"
	"time"
)

// A board started with its cable out has to hear so before it runs, and what
// it says about being switched off has to come back.
func TestABoardHearsItsCableIsOutAndSaysWhenItIsOff(t *testing.T) {
	b, err := ListenButtonsTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	b.PresetUSBPower(false)
	conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(b.Port())))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	var msg [msgLen]byte
	if _, err := io.ReadFull(conn, msg[:]); err != nil || msg[0] != usbPowerTag || msg[1] != 0 {
		t.Fatalf("on connecting the board heard %v (%v), want no USB power", msg, err)
	}
	for _, off := range []bool{true, false} {
		say := [msgLen]byte{offTag}
		if off {
			say[1] = 1
		}
		if _, err := conn.Write(say[:]); err != nil {
			t.Fatal(err)
		}
		for end := time.Now().Add(5 * time.Second); b.Off() != off; time.Sleep(time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("the board said off=%v and it was not noted", off)
			}
		}
	}
}

// A change made before the board has connected still reaches it, once.
func TestACableChangeBeforeTheBoardConnectsStillReachesIt(t *testing.T) {
	b, err := ListenButtonsTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	_ = b.USBPower(false)
	conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(b.Port())))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	var msg [msgLen]byte
	if _, err := io.ReadFull(conn, msg[:]); err != nil || msg[0] != usbPowerTag || msg[1] != 0 {
		t.Fatalf("on connecting the board heard %v (%v), want no USB power", msg, err)
	}
	_ = b.USBPower(false)
	_ = conn.SetDeadline(time.Now().Add(200 * time.Millisecond))
	if n, _ := io.ReadFull(conn, msg[:]); n != 0 {
		t.Fatalf("the board was told again of a cable that had not moved: %v", msg)
	}
}
