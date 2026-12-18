package bluetooth

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ATT opcodes (Core Vol 3, Part F, 3.4).
const (
	attError          = 0x01
	attMTUReq         = 0x02
	attFindInfoReq    = 0x04
	attReadByTypeReq  = 0x08
	attReadReq        = 0x0A
	attReadBlobReq    = 0x0C
	attReadByGroupReq = 0x10
	attWriteReq       = 0x12
	attNotify         = 0x1B
	attIndicate       = 0x1D
	attConfirm        = 0x1E
	attWriteCmd       = 0x52
)

// MTU is the largest ATT packet this central takes: what fits the 251-byte
// link-layer payload the nRF52's SoftDevice offers, less L2CAP's four.
const MTU = 247

// requestTimeout is the specification's 30 s for an ATT transaction, doubled
// because an emulated board runs slower than the wall clock.
const requestTimeout = 60 * time.Second

// AttError is an ATT Error Response from the board.
type AttError struct {
	Request byte
	Handle  uint16
	Code    byte
}

func (e *AttError) Error() string {
	name, ok := attErrorNames[e.Code]
	if !ok {
		name = fmt.Sprintf("error 0x%02X", e.Code)
	}
	return fmt.Sprintf("bluetooth: the board refused request 0x%02X on handle 0x%04X: %s", e.Request, e.Handle, name)
}

// NeedsPairing says whether the board refused because the link is not
// encrypted or not authenticated, which pairing fixes.
func (e *AttError) NeedsPairing() bool {
	return e.Code == 0x05 || e.Code == 0x0F || e.Code == 0x08
}

var attErrorNames = map[byte]string{
	0x01: "invalid handle", 0x02: "read not permitted", 0x03: "write not permitted",
	0x05: "insufficient authentication", 0x06: "request not supported",
	0x07: "invalid offset", 0x08: "insufficient authorisation",
	0x0A: "attribute not found", 0x0D: "invalid attribute value length",
	0x0F: "insufficient encryption",
}

// ATT is the central's ATT client on one link.
type ATT struct {
	ch   *channels
	done <-chan struct{}

	reqMu  sync.Mutex // one request outstanding, as the protocol requires
	mu     sync.Mutex
	waitOp byte
	resp   chan []byte
	mtu    int
	notify map[uint16]func([]byte)
}

func newATT(ch *channels) *ATT {
	a := &ATT{ch: ch, done: ch.link.Done(), mtu: 23, notify: map[uint16]func([]byte){}}
	ch.handle(cidATT, a.receive)
	return a
}

// MTU is the ATT MTU both ends have agreed.
func (a *ATT) MTU() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.mtu
}

func (a *ATT) receive(p []byte) {
	if len(p) == 0 {
		return
	}
	switch p[0] {
	case attNotify, attIndicate:
		if len(p) < 3 {
			return
		}
		if p[0] == attIndicate {
			a.ch.send(cidATT, []byte{attConfirm})
		}
		a.mu.Lock()
		fn := a.notify[binary.LittleEndian.Uint16(p[1:])]
		a.mu.Unlock()
		if fn != nil {
			fn(append([]byte(nil), p[3:]...))
		}
		return
	}
	if serverRequests[p[0]] {
		a.serve(p)
		return
	}
	a.mu.Lock()
	resp, want := a.resp, a.waitOp
	a.mu.Unlock()
	if resp != nil && (p[0] == want || p[0] == attError) {
		resp <- p
	}
}

// serverRequests are the requests a client sends a server. The board is a
// client too - Bluefruit exchanges its MTU as soon as it connects - and an ATT
// request left unanswered for 30 s ends ATT on that link for good, after
// which the board drops every write without a word.
var serverRequests = map[byte]bool{
	attMTUReq: true, attFindInfoReq: true, 0x06: true, attReadByTypeReq: true,
	attReadReq: true, attReadBlobReq: true, 0x0E: true, attReadByGroupReq: true,
	attWriteReq: true, 0x16: true, 0x18: true, 0x20: true,
}

// serve answers the board's request as a server holding no attributes: its
// MTU, and "attribute not found" or "not supported" for everything else.
func (a *ATT) serve(p []byte) {
	if p[0] == attMTUReq {
		if len(p) >= 3 {
			a.mu.Lock()
			a.mtu = min(MTU, int(binary.LittleEndian.Uint16(p[1:])))
			a.mu.Unlock()
		}
		a.ch.send(cidATT, []byte{attMTUReq + 1, byte(MTU), byte(MTU >> 8)})
		return
	}
	handle := uint16(0)
	if len(p) >= 3 {
		handle = binary.LittleEndian.Uint16(p[1:])
	}
	code := byte(0x06) // request not supported
	switch p[0] {
	case attFindInfoReq, 0x06, attReadByTypeReq, attReadByGroupReq:
		code = 0x0A // attribute not found
	case attReadReq, attReadBlobReq, attWriteReq:
		code = 0x01 // invalid handle
	}
	a.ch.send(cidATT, []byte{attError, p[0], byte(handle), byte(handle >> 8), code})
}

// request sends one ATT request and waits for its response.
func (a *ATT) request(req []byte) ([]byte, error) {
	a.reqMu.Lock()
	defer a.reqMu.Unlock()
	resp := make(chan []byte, 1)
	a.mu.Lock()
	a.resp, a.waitOp = resp, req[0]+1
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.resp = nil
		a.mu.Unlock()
	}()
	a.ch.send(cidATT, req)
	select {
	case p := <-resp:
		if p[0] == attError {
			if len(p) < 5 {
				return nil, errors.New("bluetooth: a short ATT error response")
			}
			return nil, &AttError{Request: p[1], Handle: binary.LittleEndian.Uint16(p[2:]), Code: p[4]}
		}
		return p, nil
	case <-a.done:
		return nil, ErrLinkLost
	case <-time.After(requestTimeout):
		return nil, fmt.Errorf("bluetooth: no answer to ATT request 0x%02X", req[0])
	}
}

// ExchangeMTU offers an MTU and keeps the smaller of the two.
func (a *ATT) ExchangeMTU(mtu int) (int, error) {
	p, err := a.request([]byte{attMTUReq, byte(mtu), byte(mtu >> 8)})
	if err != nil {
		return 0, err
	}
	if len(p) < 3 {
		return 0, errors.New("bluetooth: a short MTU response")
	}
	agreed := min(mtu, int(binary.LittleEndian.Uint16(p[1:])))
	a.mu.Lock()
	a.mtu = agreed
	a.mu.Unlock()
	return agreed, nil
}

// Read reads an attribute's whole value, following with Read Blob while
// each part fills the MTU.
func (a *ATT) Read(handle uint16) ([]byte, error) {
	p, err := a.request([]byte{attReadReq, byte(handle), byte(handle >> 8)})
	if err != nil {
		return nil, err
	}
	value := append([]byte(nil), p[1:]...)
	for len(p)-1 == a.MTU()-1 {
		off := len(value)
		p, err = a.request([]byte{attReadBlobReq, byte(handle), byte(handle >> 8), byte(off), byte(off >> 8)})
		if err != nil {
			var ae *AttError
			if errors.As(err, &ae) && ae.Code == 0x07 {
				break
			}
			return nil, err
		}
		value = append(value, p[1:]...)
	}
	return value, nil
}

// Write writes a value with a Write Request, which the board acknowledges.
func (a *ATT) Write(handle uint16, value []byte) error {
	if len(value) > a.MTU()-3 {
		return fmt.Errorf("bluetooth: %d bytes do not fit an MTU of %d", len(value), a.MTU())
	}
	_, err := a.request(append([]byte{attWriteReq, byte(handle), byte(handle >> 8)}, value...))
	return err
}

// WriteCommand writes a value with no acknowledgement, as a phone app sends
// to a serial characteristic.
func (a *ATT) WriteCommand(handle uint16, value []byte) error {
	if len(value) > a.MTU()-3 {
		return fmt.Errorf("bluetooth: %d bytes do not fit an MTU of %d", len(value), a.MTU())
	}
	a.ch.send(cidATT, append([]byte{attWriteCmd, byte(handle), byte(handle >> 8)}, value...))
	return nil
}

// OnValue calls fn with every notification or indication for a handle.
func (a *ATT) OnValue(handle uint16, fn func([]byte)) {
	a.mu.Lock()
	a.notify[handle] = fn
	a.mu.Unlock()
}
