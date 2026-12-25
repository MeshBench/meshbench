package companion

import (
	"errors"
	"net"
	"strconv"
	"testing"
)

// A port another program has on this computer's own address is refused for
// every address too, on the systems that would share it as on those that would
// not.
func TestAPortHeldOnLoopbackIsTaken(t *testing.T) {
	for _, own := range []string{"127.0.0.1", "::1"} {
		held, err := net.Listen("tcp", net.JoinHostPort(own, "0"))
		if err != nil {
			continue // no IPv6 here
		}
		_, port, _ := net.SplitHostPort(held.Addr().String())
		l, err := ListenTCP("0.0.0.0:"+port, &fakeSerial{})
		if !errors.Is(err, ErrPortTaken) {
			t.Errorf("port %s is held on %s and serving on it answered %v", port, own, err)
		}
		if l != nil {
			_ = l.Close()
		}
		_ = held.Close()
	}
}

// Only a taken port is called one.
func TestAPortThatDoesNotExistIsNotCalledTaken(t *testing.T) {
	if _, err := ListenTCP("0.0.0.0:"+strconv.Itoa(1<<17), nil); err == nil || errors.Is(err, ErrPortTaken) {
		t.Errorf("port 131072 answered %v", err)
	}
}
