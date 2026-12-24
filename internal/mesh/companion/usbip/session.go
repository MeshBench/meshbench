package usbip

import (
	"encoding/binary"
	"io"
	"net"
	"sync"
	"time"
)

// session is one attached host's URBs for one device.
//
// Control and bulk OUT complete at once. A bulk IN waits for the node to say
// something, and the notification endpoint never completes, which is what a
// CDC device with nothing to notify does: the host unlinks those when it
// lets go.
type session struct {
	c     net.Conn
	d     *Device
	frame time.Duration
	wm    sync.Mutex

	mu   sync.Mutex
	ins  []header // bulk IN requests waiting for the node's output
	held map[uint32]bool

	// fm makes filling a request one step: taking the oldest request, the
	// bytes for it and sending its reply. Both the read loop and the pump
	// fill, and interleaved they put the second chunk in the first request
	// or answer the second before the first; a host that keeps several
	// reads open - Linux's cdc-acm keeps sixteen - then sees the stream
	// scrambled.
	fm sync.Mutex
}

func (s *session) send(b []byte) error {
	s.wm.Lock()
	defer s.wm.Unlock()
	_, err := s.c.Write(b)
	return err
}

func (s *session) run() {
	s.held = map[uint32]bool{}
	done := make(chan struct{})
	defer close(done)
	go s.pump(done)
	for {
		h, err := readHeader(s.c)
		if err != nil {
			return
		}
		switch h.Command {
		case cmdSubmit:
			if !s.submit(h) {
				return
			}
		case cmdUnlink:
			if s.send(reply(retUnlink, h.Seq, s.unlink(h.A), nil, 0)) != nil {
				return
			}
		default:
			return
		}
	}
}

// submit handles one CMD_SUBMIT; false ends the session.
func (s *session) submit(h header) bool {
	length := int(h.B)
	var data []byte
	if h.Dir == dirOut && length > 0 {
		data = make([]byte, length)
		if _, err := io.ReadFull(s.c, data); err != nil {
			return false
		}
	}
	switch {
	case h.EP == 0:
		r, ok := s.d.control(h.Setup, data)
		status := int32(0)
		if !ok {
			status, r = errPipe, nil
		}
		if h.Dir == dirOut {
			// An OUT transfer reports how much it took, and carries no data back.
			out := reply(retSubmit, h.Seq, status, nil, h.D)
			if ok {
				putLen(out, len(data))
			}
			return s.send(out) == nil
		}
		return s.send(reply(retSubmit, h.Seq, status, r, h.D)) == nil
	case h.Dir == dirOut:
		if !s.d.muted.Load() {
			_ = s.d.ToNode(data)
		}
		out := reply(retSubmit, h.Seq, 0, nil, h.D)
		putLen(out, len(data))
		return s.send(out) == nil
	case h.EP == s.d.dataIn():
		s.mu.Lock()
		s.ins = append(s.ins, h)
		s.mu.Unlock()
		s.flush()
		return true
	default:
		s.mu.Lock()
		s.held[h.Seq] = true
		s.mu.Unlock()
		return true
	}
}

// unlink withdraws a request still waiting, and says whether it was.
func (s *session) unlink(seq uint32) int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.held[seq] {
		delete(s.held, seq)
		return errConnReset
	}
	for i, h := range s.ins {
		if h.Seq == seq {
			s.ins = append(s.ins[:i], s.ins[i+1:]...)
			return errConnReset
		}
	}
	return 0
}

// usbFrame is a full-speed bus's frame.
const usbFrame = time.Millisecond

// flush completes waiting bulk INs with whatever the node has said.
func (s *session) flush() {
	s.fm.Lock()
	defer s.fm.Unlock()
	for s.d.pending() {
		s.mu.Lock()
		if len(s.ins) == 0 {
			s.mu.Unlock()
			return
		}
		h := s.ins[0]
		s.ins = s.ins[1:]
		s.mu.Unlock()
		if s.send(reply(retSubmit, h.Seq, 0, s.d.take(int(h.B)), h.D)) != nil {
			return
		}
	}
}

func (s *session) pump(done chan struct{}) {
	for {
		select {
		case <-done:
			return
		case <-s.d.wake:
			// What the node says within one frame goes out as one transfer,
			// as a real device's endpoint packs it. Each write sent on its
			// own put a firmware's two-byte writes microseconds apart, and
			// Chrome's Web Serial on Linux reads the second of those as the
			// device gone: a bootloader's six-byte ack failed every flash.
			time.Sleep(s.frame)
			s.flush()
		}
	}
}

// putLen sets a RET_SUBMIT's actual length, for an OUT transfer that carries
// no data back but must say how much it took.
func putLen(b []byte, n int) { binary.BigEndian.PutUint32(b[24:], uint32(n)) }
