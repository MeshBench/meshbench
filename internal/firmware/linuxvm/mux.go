package linuxvm

import (
	"encoding/binary"
	"io"
	"sync"
)

// Mux carries several byte streams over the one channel QEMU gives the guest.
//
// One channel rather than a network: a VM network needs QEMU built with user
// networking, which its Windows build is not, and a character socket is the
// same on every system. Channel 0 is the agent's control messages, one JSON
// object a frame; every other channel is one node's bridge connection. A frame
// is the channel (2 bytes), the length (4), the bytes; an empty frame closes.
type Mux struct {
	w  io.Writer
	wm sync.Mutex

	mu    sync.Mutex
	dests map[uint16]io.WriteCloser
}

// NewMux writes frames to w.
func NewMux(w io.Writer) *Mux { return &Mux{w: w, dests: map[uint16]io.WriteCloser{}} }

const maxFrame = 64 << 10

// Send writes p on a channel, in frames no larger than the reader takes.
func (m *Mux) Send(ch uint16, p []byte) error {
	for len(p) > 0 {
		n := min(len(p), maxFrame)
		if err := m.frame(ch, p[:n]); err != nil {
			return err
		}
		p = p[n:]
	}
	return nil
}

// Close tells the far end a channel has ended.
func (m *Mux) Close(ch uint16) error { return m.frame(ch, nil) }

func (m *Mux) frame(ch uint16, p []byte) error {
	// One write a frame: across a virtio port each write is a buffer and a
	// wake-up on the far side, so a header sent apart doubles the latency of
	// every bridge round trip.
	b := make([]byte, 6+len(p))
	binary.BigEndian.PutUint16(b, ch)
	binary.BigEndian.PutUint32(b[2:], uint32(len(p)))
	copy(b[6:], p)
	m.wm.Lock()
	defer m.wm.Unlock()
	_, err := m.w.Write(b)
	return err
}

// Route sends what arrives on a channel to w, until the channel closes.
func (m *Mux) Route(ch uint16, w io.WriteCloser) {
	m.mu.Lock()
	m.dests[ch] = w
	m.mu.Unlock()
}

// Pump sends what r yields on a channel, and closes the channel at its end.
func (m *Mux) Pump(ch uint16, r io.Reader) {
	buf := make([]byte, 32<<10)
	for {
		n, err := r.Read(buf)
		if n > 0 && m.Send(ch, buf[:n]) != nil {
			return
		}
		if err != nil {
			_ = m.Close(ch)
			return
		}
	}
}

// Run reads frames from r until it ends, handing channel 0 to control.
func (m *Mux) Run(r io.Reader, control func([]byte)) error {
	var h [6]byte
	for {
		if _, err := io.ReadFull(r, h[:]); err != nil {
			return err
		}
		ch, n := binary.BigEndian.Uint16(h[:]), binary.BigEndian.Uint32(h[2:])
		if n > 1<<26 {
			return io.ErrShortBuffer
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(r, p); err != nil {
			return err
		}
		if ch == 0 {
			control(p)
			continue
		}
		m.deliver(ch, p)
	}
}

func (m *Mux) deliver(ch uint16, p []byte) {
	m.mu.Lock()
	w := m.dests[ch]
	if len(p) == 0 {
		delete(m.dests, ch)
	}
	m.mu.Unlock()
	if w == nil {
		return
	}
	if len(p) == 0 {
		_ = w.Close()
		return
	}
	_, _ = w.Write(p)
}

// Control sends one control message, whole: it is never split, because the
// far end reads one message a frame.
func (m *Mux) Control(p []byte) error { return m.frame(0, p) }
