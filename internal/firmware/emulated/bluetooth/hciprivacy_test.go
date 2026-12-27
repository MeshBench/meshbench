package bluetooth

import (
	"context"
	"testing"
	"time"
)

// The Core specification's own sample for ah (Vol 3, Part H, Appendix D.7).
func TestAResolvableAddressIsTheSpecificationsOwn(t *testing.T) {
	irk := reverse16([16]byte{0xec, 0x02, 0x34, 0xa3, 0x57, 0xc8, 0xad, 0x05, 0x34, 0x10, 0x10, 0xa6, 0x0a, 0x39, 0x7d, 0x9b})
	got := resolvableAddress(irk, [3]byte{0x94, 0x81, 0x70})
	if want := ([6]byte{0xaa, 0xfb, 0x0d, 0x94, 0x81, 0x70}); got != want {
		t.Errorf("got %x, want %x", got, want)
	}
}

// A host that leaves its private address to the controller is told it, is on
// the air under it, and hears of a connection in the form it asked for.
func TestTheControllerKeepsThePrivateAddress(t *testing.T) {
	c := newTestController(t)
	h := dialHost(t, c)
	ask := func(op uint16, p ...byte) []byte {
		h.command(op, p...)
		_, answer := h.event()
		return answer[3:]
	}
	if got := ask(0x202c, make([]byte, 7)...); got[0] != unknownConnection {
		t.Errorf("with no key it answered %x", got)
	}
	ask(0x2001, 0x77, 0x1a, 3, 0, 0, 0, 0, 0)
	ask(0x2027, append(make([]byte, 23), []byte("sixteen byte key")...)...)
	got := ask(0x202c, make([]byte, 7)...)
	if len(got) != 7 || got[0] != 0 || got[6]>>6 != 1 {
		t.Fatalf("the private address was answered as %x", got)
	}
	ask(0x2006, 0, 1, 0, 1, 0, 3, 0, 0, 0, 0, 0, 0, 0, 7, 0)
	ask(0x200a, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	central, err := c.Dial(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer central.Link.Close()
	_, p := h.event()
	if p[0] != 0x0a || string(p[12:18]) != string(got[1:]) {
		t.Errorf("the host was told of its connection as %x", p)
	}
}
