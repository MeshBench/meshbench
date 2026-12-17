package bluetooth

import (
	"encoding/binary"
	"sync"
)

// The fixed channels a Bluetooth LE link carries (Core Vol 3, Part A, 2.1).
const (
	cidATT       = 0x0004
	cidSignaling = 0x0005
	cidSMP       = 0x0006
)

// linkPayload is the largest data PDU payload without the length
// extension, which this central does not ask for.
const linkPayload = 27

// channels reassembles what the board sends into L2CAP frames and hands each
// to the handler for its channel; it splits what the central sends to the
// link's payload size.
type channels struct {
	link *Link

	mu       sync.Mutex
	partial  []byte
	want     int
	handlers map[uint16]func([]byte)
}

func newChannels(l *Link) *channels {
	c := &channels{link: l, handlers: map[uint16]func([]byte){}}
	c.handlers[cidSignaling] = c.signaling
	l.mu.Lock()
	l.onData = c.receive
	l.mu.Unlock()
	return c
}

func (c *channels) handle(cid uint16, h func([]byte)) {
	c.mu.Lock()
	c.handlers[cid] = h
	c.mu.Unlock()
}

// send puts one L2CAP frame on the link: a start fragment and as many
// continuations as it needs.
func (c *channels) send(cid uint16, payload []byte) {
	frame := make([]byte, 4+len(payload))
	binary.LittleEndian.PutUint16(frame, uint16(len(payload)))
	binary.LittleEndian.PutUint16(frame[2:], cid)
	copy(frame[4:], payload)
	llid := byte(2)
	for len(frame) > 0 {
		n := min(len(frame), linkPayload)
		c.link.Queue(llid, frame[:n])
		frame, llid = frame[n:], 1
	}
}

// receive takes LLID 2, which starts a frame, and LLID 1, which continues
// one. A continuation with no start is dropped, as is a start that arrives
// while a frame is still incomplete - the link layer has lost a packet and
// the frame cannot be finished.
func (c *channels) receive(llid byte, p []byte) {
	c.mu.Lock()
	switch {
	case llid == 2 && len(p) >= 4:
		c.partial = append([]byte(nil), p...)
		c.want = 4 + int(binary.LittleEndian.Uint16(p))
	case llid == 1 && c.partial != nil:
		c.partial = append(c.partial, p...)
	default:
		c.mu.Unlock()
		return
	}
	if len(c.partial) < c.want {
		c.mu.Unlock()
		return
	}
	frame := c.partial[:c.want]
	c.partial = nil
	h := c.handlers[binary.LittleEndian.Uint16(frame[2:])]
	c.mu.Unlock()
	if h != nil {
		h(frame[4:])
	}
}

// signaling refuses a connection parameter update and answers anything else
// it does not do with Command Not Understood. The board asks for its
// preferred interval; the central keeps the one it chose, which is the
// central's right and costs the board nothing but a little latency.
func (c *channels) signaling(p []byte) {
	if len(p) < 4 {
		return
	}
	code, id := p[0], p[1]
	switch code {
	case 0x12: // connection parameter update request: rejected
		c.send(cidSignaling, []byte{0x13, id, 2, 0, 1, 0})
	case 0x01, 0x13: // a reject or a response is never answered
	default:
		c.send(cidSignaling, []byte{0x01, id, 2, 0, 0, 0})
	}
}
