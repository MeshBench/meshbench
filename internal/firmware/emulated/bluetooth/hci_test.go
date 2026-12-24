package bluetooth

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net"
	"path/filepath"
	"testing"
	"time"
)

// host is the board's side of the controller's socket: Bluedroid, as the
// emulator's esp32-vhci device carries it.
type host struct {
	t *testing.T
	c net.Conn
	r *bufio.Reader
}

func dialHost(t *testing.T, c *Controller) *host {
	t.Helper()
	conn, err := net.Dial("unix", c.Path())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return &host{t: t, c: conn, r: bufio.NewReader(conn)}
}

func (h *host) command(op uint16, p ...byte) {
	h.t.Helper()
	if _, err := h.c.Write(append([]byte{1, byte(op), byte(op >> 8), byte(len(p))}, p...)); err != nil {
		h.t.Fatal(err)
	}
}

// event reads the next event, skipping the completed-packets counts the
// controller sends for flow control.
func (h *host) event() (byte, []byte) {
	h.t.Helper()
	_ = h.c.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		kind, err := h.r.ReadByte()
		if err != nil {
			h.t.Fatal(err)
		}
		if kind == 0x02 {
			var hd [4]byte
			_, _ = io.ReadFull(h.r, hd[:])
			_, _ = io.ReadFull(h.r, make([]byte, int(hd[2])|int(hd[3])<<8))
			continue
		}
		var hd [2]byte
		if _, err := io.ReadFull(h.r, hd[:]); err != nil {
			h.t.Fatal(err)
		}
		p := make([]byte, hd[1])
		if _, err := io.ReadFull(h.r, p); err != nil {
			h.t.Fatal(err)
		}
		if hd[0] != 0x13 {
			return hd[0], p
		}
	}
}

func newTestController(t *testing.T) *Controller {
	t.Helper()
	c, err := ListenHCI(filepath.Join(t.TempDir(), "hci.sock"), [6]byte{1, 2, 3, 4, 5, 6})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// The host's start-up questions are answered with what it needs to go on:
// the address it was given, and LE on a second feature page, without which a
// host built for BR/EDR as well never starts LE.
func TestTheControllerAnswersStartUp(t *testing.T) {
	c := newTestController(t)
	h := dialHost(t, c)
	h.command(0x1009)
	if code, p := h.event(); code != 0x0e || !bytes.Equal(p[4:10], []byte{1, 2, 3, 4, 5, 6}) {
		t.Fatalf("Read BD_ADDR answered %02x %x", code, p)
	}
	h.command(0x1004, 1)
	if _, p := h.event(); p[4] != 1 || p[6]&0x02 == 0 {
		t.Errorf("feature page 1 does not say LE is supported by the host: %x", p)
	}
	h.command(0x2017, make([]byte, 32)...)
	// AES-128 of zeros under a zero key, least significant byte first.
	want := reversed([]byte{0x66, 0xe9, 0x4b, 0xd4, 0xef, 0x8a, 0x2c, 0x3b, 0x88, 0x4c, 0xfa, 0x59, 0xca, 0x34, 0x2b, 0x2e})
	if _, p := h.event(); !bytes.Equal(p[4:], want) {
		t.Errorf("LE Encrypt gave %x", p[4:])
	}
}

// A board that is not advertising cannot be connected to; one that is gets
// LE Connection Complete, then data both ways, then encryption with the key
// its host holds.
func TestTheControllerConnectsAndEncrypts(t *testing.T) {
	c := newTestController(t)
	h := dialHost(t, c)
	if _, err := c.Dial(lasting(t, 200*time.Millisecond)); err == nil {
		t.Fatal("connected to a board that was not advertising")
	}
	h.command(0x2008, 3, 2, 1, 6)
	h.event()
	h.command(0x200a, 1)
	h.event()
	central, err := c.Dial(lasting(t, 2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if code, p := h.event(); code != 0x3e || p[0] != 0x01 || p[4] != 1 {
		t.Fatalf("not a connection with the board as peripheral: %02x %x", code, p)
	}
	if !bytes.Equal(central.Advert().Data, []byte{2, 1, 6}) {
		t.Errorf("the advertisement was %x", central.Advert().Data)
	}

	key := [16]byte{9, 8, 7}
	done := make(chan error, 1)
	go func() { done <- central.Link.Encrypt(key) }()
	if code, p := h.event(); code != 0x3e || p[0] != 0x05 {
		t.Fatalf("no LTK request: %02x %x", code, p)
	}
	h.command(0x201a, append([]byte{1, 0}, key[:]...)...)
	if code, _ := h.event(); code != 0x0e {
		t.Fatalf("the LTK reply was not completed: %02x", code)
	}
	if code, p := h.event(); code != 0x08 || p[0] != 0 || p[3] != 1 {
		t.Fatalf("encryption not reported on: %02x %x", code, p)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	central.Link.Close()
	if code, p := h.event(); code != 0x05 || p[3] != 0x13 {
		t.Errorf("not disconnected as a phone walking away: %02x %x", code, p)
	}
	if !errors.Is(central.Link.Err(), ErrClosed) {
		t.Errorf("the link ended with %v", central.Link.Err())
	}
}

// A companion is known by the service it advertises, in its advert or in its
// answer to a scan. ZephCore's build does not say Bluetooth in its name, and
// the card offered no way to connect to it.
func TestACompanionIsKnownByItsAdvert(t *testing.T) {
	for _, op := range []uint16{0x2008, 0x2009} {
		c := newTestController(t)
		h := dialHost(t, c)
		data := append([]byte{18, 17, 0x07}, uartService[:]...)
		if c.OffersSerial() {
			t.Fatal("a silent board offers a companion")
		}
		h.command(op, data...)
		h.event()
		if !c.OffersSerial() {
			t.Errorf("command %#x named the serial service and it was missed", op)
		}
	}
}

// The host counting packets back is not asking anything. NimBLE took the
// answer it was given for one to a command it never sent, and reset.
func TestTheHostsPacketCountIsNotAnswered(t *testing.T) {
	h := dialHost(t, newTestController(t))
	h.command(0x0c35, 1, 1, 0, 3, 0)
	h.command(0x1009)
	if code, p := h.event(); code != 0x0e || p[1] != 0x09 || p[2] != 0x10 {
		t.Errorf("event %#x % x, want the answer to the command after it", code, p)
	}
}

// A maker's own command answered as done, with nothing in the answer, was
// taken for a broken controller, and NimBLE reset it without end.
func TestAMakersOwnCommandIsUnknown(t *testing.T) {
	h := dialHost(t, newTestController(t))
	h.command(0xfc01)
	if code, p := h.event(); code != 0x0e || !bytes.Equal(p, []byte{1, 0x01, 0xfc, unknownCommand}) {
		t.Errorf("event %#x % x, want Command Complete saying the command is unknown", code, p)
	}
}
