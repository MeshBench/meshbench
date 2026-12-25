package bluetooth

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net"
	"strconv"
	"testing"
	"time"
)

// fakeBoard dials an Air the way MeshBenchBleAir does and plays a peripheral
// with an ATT server of one answer.
type fakeBoard struct {
	conn net.Conn
}

func dialFake(t *testing.T, air *Air) *fakeBoard {
	t.Helper()
	c, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(air.Port())))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return &fakeBoard{conn: c}
}

func (b *fakeBoard) send(access uint32, pdu []byte) {
	body := make([]byte, 14+len(pdu))
	binary.LittleEndian.PutUint32(body[10:], access)
	copy(body[14:], pdu)
	msg := append([]byte{'T', byte(len(body)), byte(len(body) >> 8)}, body...)
	_, _ = b.conn.Write(msg) // a write after the test ends goes nowhere
}

// receive reports false once the air is gone, which is the test ending.
func (b *fakeBoard) receive() (uint32, []byte, bool) {
	_ = b.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	tag, body, err := readMessage(b.conn)
	if err != nil || tag != 'R' || len(body) < 4 {
		return 0, nil, false
	}
	return binary.LittleEndian.Uint32(body), body[4:], true
}

func TestALinkCarriesAnATTRequestAndItsAnswer(t *testing.T) {
	air, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = air.Close() }()
	board := dialFake(t, air)
	// A board stops advertising once it takes a CONNECT_IND; an advert
	// after the connection's first packet would read as the link lost.
	taken := make(chan struct{})
	go func() {
		for {
			select {
			case <-taken:
				return
			default:
			}
			board.send(AdvertisingAccess, []byte{0x40, 6, 1, 2, 3, 4, 5, 0xC0})
			time.Sleep(5 * time.Millisecond)
		}
	}()
	answered := make(chan []byte, 1)
	go func() {
		if access, pdu, ok := board.receive(); !ok || access != AdvertisingAccess || pdu[0]&0x0F != 5 {
			t.Errorf("expected CONNECT_IND, got %x on %08x", pdu, access)
			return
		}
		close(taken)
		time.Sleep(10 * time.Millisecond) // the last advert lands first
		// The connection, by the link layer's rules: the board's SN moves on
		// when the central acknowledges it, its NESN when it takes a new
		// packet, and the one carrying an ATT request gets an answer.
		var sn, nesn byte
		var pending []byte
		for {
			access, pdu, ok := board.receive()
			if !ok {
				return
			}
			if access != connectionAccess {
				continue
			}
			if pdu[0]>>2&1 != sn {
				sn ^= 1
				pending = nil
			}
			if pdu[0]>>3&1 == nesn {
				nesn ^= 1
				if pdu[1] > 0 && pdu[0]&3 == 2 && pdu[6] == attMTUReq {
					answered <- pdu
					pending = []byte{0x02, 7, 3, 0, 4, 0, 0x03, 100, 0}
				}
			}
			reply := []byte{0x01, 0}
			if pending != nil {
				reply = append([]byte(nil), pending...)
			}
			reply[0] |= nesn<<2 | sn<<3
			board.send(connectionAccess, reply)
		}
	}()
	c, err := air.Dial(lasting(t, 5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	mtu, err := c.ATT.ExchangeMTU(247)
	if err != nil {
		t.Fatal(err)
	}
	if mtu != 100 {
		t.Errorf("agreed MTU %d, want the board's 100", mtu)
	}
	req := <-answered
	if want := []byte{attMTUReq, 247, 0}; !bytes.Equal(req[6:9], want) {
		t.Errorf("request %x, want %x", req[6:9], want)
	}
}

// A board that hangs up waits for the central to acknowledge it, and holds
// the radio until it does: the central answers LL_TERMINATE_IND with an
// empty PDU that acknowledges it, and only then lets the link go.
func TestALinkAcknowledgesTheBoardHangingUp(t *testing.T) {
	air, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = air.Close() }()
	board := dialFake(t, air)
	taken := make(chan struct{})
	go func() {
		for {
			select {
			case <-taken:
				return
			default:
			}
			board.send(AdvertisingAccess, []byte{0x40, 6, 1, 2, 3, 4, 5, 0xC0})
			time.Sleep(5 * time.Millisecond)
		}
	}()
	acked := make(chan []byte, 1)
	go func() {
		if _, _, ok := board.receive(); !ok {
			return
		}
		close(taken)
		time.Sleep(10 * time.Millisecond)
		for terminated := false; ; {
			access, pdu, ok := board.receive()
			if !ok {
				return
			}
			if access != connectionAccess {
				continue
			}
			if terminated {
				acked <- pdu
				return
			}
			// SN 0, and NESN 1 for the central's first packet; reason 0x13,
			// the remote user ending it.
			board.send(connectionAccess, []byte{0x03 | 1<<2, 2, llTerminateInd, 0x13})
			terminated = true
		}
	}()
	c, err := air.Dial(lasting(t, 5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	select {
	case pdu := <-acked:
		if pdu[0]>>2&1 != 1 || pdu[1] != 0 {
			t.Errorf("the central answered %x, want an empty PDU with NESN 1", pdu)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the central never acknowledged LL_TERMINATE_IND")
	}
	<-c.Link.Done()
	if !errors.Is(c.Link.Err(), ErrLinkLost) {
		t.Errorf("the link ended with %v, want it lost", c.Link.Err())
	}
}

// One advert already on air when the board took the connection can arrive
// after its first answer, and is not the board letting the link go; a run of
// them with no connection event between is.
func TestALateAdvertDoesNotEndALink(t *testing.T) {
	air, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = air.Close() }()
	board := dialFake(t, air)
	advert := []byte{0x40, 6, 1, 2, 3, 4, 5, 0xC0}
	taken := make(chan struct{})
	go func() {
		for {
			select {
			case <-taken:
				return
			default:
			}
			board.send(AdvertisingAccess, advert)
			time.Sleep(5 * time.Millisecond)
		}
	}()
	step := make(chan struct{})
	go func() {
		if _, _, ok := board.receive(); !ok {
			return
		}
		close(taken)
		time.Sleep(10 * time.Millisecond)
		board.send(connectionAccess, []byte{0x01 | 1<<2, 0}) // the first answer
		board.send(AdvertisingAccess, advert)                // late, from before it
		board.send(connectionAccess, []byte{0x01 | 1<<3, 0}) // the link goes on
		<-step
		for range lostAfter {
			board.send(AdvertisingAccess, advert)
		}
	}()
	c, err := air.Dial(lasting(t, 5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-c.Link.Done():
		t.Fatalf("one late advert ended the link: %v", c.Link.Err())
	case <-time.After(200 * time.Millisecond):
	}
	close(step)
	select {
	case <-c.Link.Done():
		if !errors.Is(c.Link.Err(), ErrLinkLost) {
			t.Errorf("the link ended with %v, want it lost", c.Link.Err())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the board advertising again did not end the link")
	}
}

// lasting is a context for a dial that should not take longer than wait.
func lasting(t *testing.T, wait time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	t.Cleanup(cancel)
	return ctx
}
