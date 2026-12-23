package bluetooth

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// Nordic's UART service, which MeshCore's companion speaks over Bluetooth:
// the central writes to RX and the board notifies on TX.
var (
	uartService = mustUUID("6e400001-b5a3-f393-e0a9-e50e24dcca9e")
	uartRX      = mustUUID("6e400002-b5a3-f393-e0a9-e50e24dcca9e")
	uartTX      = mustUUID("6e400003-b5a3-f393-e0a9-e50e24dcca9e")
)

// ErrNeedsPairing is a board refusing its serial service on a link that is
// not encrypted and authenticated, which MeshCore's companion requires.
var ErrNeedsPairing = errors.New("bluetooth: the board's serial service needs pairing first - " +
	"the PIN is on the board's screen, or the build's own where it has no screen")

// SerialService is a companion's byte stream carried over Bluetooth, in the
// shape a serial port's is: MeshCore's '<' frames typed in, its '>' frames
// handed to whoever has claimed it. Over Bluetooth each frame is one write
// or one notification, so the framing is taken off on the way in and put
// back on the way out, and every transport that serves a companion over a
// serial stream - TCP, a virtual serial port, USB - carries this one
// unchanged.
type SerialService struct {
	att *ATT
	rx  uint16

	mu      sync.Mutex
	pending []byte
	out     io.Writer
	gen     int

	// queue is the frames still to write, and asked counts those written:
	// waiting is set while the last of them has not been answered.
	queue   [][]byte
	asked   int
	waiting bool
	write   func([]byte) error
}

// replyWait is how long a frame may go unanswered before the next is written
// all the same. Every companion command is answered, so this is only for one
// the board lost.
const replyWait = 3 * time.Second

// next writes the next frame, once the one before has been answered.
//
// A phone asks one thing at a time, and the board's side is built for that:
// an ESP32 build holds four frames and drops the fifth without a word. The
// bench asks seventeen things when it connects, and thirteen went unanswered
// until something asked again.
func (s *SerialService) next() error {
	s.mu.Lock()
	if s.waiting || len(s.queue) == 0 {
		s.mu.Unlock()
		return nil
	}
	f := s.queue[0]
	s.queue = s.queue[1:]
	s.waiting = true
	s.asked++
	this := s.asked
	s.mu.Unlock()
	time.AfterFunc(replyWait, func() { s.answered(this) })
	if err := s.write(f); err != nil {
		return fmt.Errorf("bluetooth: sending a companion frame: %w", err)
	}
	return nil
}

// answered lets the next frame go, if which is still the one being waited
// for.
func (s *SerialService) answered(which int) {
	s.mu.Lock()
	if !s.waiting || s.asked != which {
		s.mu.Unlock()
		return
	}
	s.waiting = false
	s.mu.Unlock()
	_ = s.next()
}

// firstPush is where the codes a companion sends unasked begin: a message
// waiting, an advert heard. Everything below it answers a command.
const firstPush = 0x80

// ends says whether a frame is the last of an answer. A contact list is the
// one answer in many frames, and only its last is the end of it.
func ends(b []byte) bool {
	const contactsStart, contact = 2, 3
	return len(b) > 0 && b[0] < firstPush && b[0] != contactsStart && b[0] != contact
}

// OpenSerialService finds the board's serial service and subscribes to it.
func OpenSerialService(att *ATT) (*SerialService, error) {
	svcs, err := att.Services()
	if err != nil {
		return nil, err
	}
	for _, s := range svcs {
		if s.UUID != uartService {
			continue
		}
		chars, err := att.Characteristics(s)
		if err != nil {
			return nil, err
		}
		var rx, tx *Characteristic
		for i := range chars {
			switch chars[i].UUID {
			case uartRX:
				rx = &chars[i]
			case uartTX:
				tx = &chars[i]
			}
		}
		if rx == nil || tx == nil {
			return nil, errors.New("bluetooth: the board's serial service is missing RX or TX")
		}
		ss := &SerialService{att: att, rx: rx.Value}
		ss.write = func(f []byte) error { return att.WriteCommand(ss.rx, f) }
		if err := att.Subscribe(*tx, ss.notified); err != nil {
			var ae *AttError
			if errors.As(err, &ae) && ae.NeedsPairing() {
				return nil, ErrNeedsPairing
			}
			return nil, err
		}
		return ss, nil
	}
	return nil, errors.New("bluetooth: the board offers no serial service - is it a companion build?")
}

// Type takes bytes a companion client sent, in MeshCore's serial framing,
// and writes each whole frame to the board.
func (s *SerialService) Type(b []byte) error {
	s.mu.Lock()
	s.pending = append(s.pending, b...)
	for len(s.pending) >= 3 {
		if s.pending[0] != '<' {
			// Not a frame start: what a client sends between frames is
			// nothing the board would read either.
			s.pending = s.pending[1:]
			continue
		}
		n := int(s.pending[1]) | int(s.pending[2])<<8
		if len(s.pending) < 3+n {
			break
		}
		s.queue = append(s.queue, append([]byte(nil), s.pending[3:3+n]...))
		s.pending = s.pending[3+n:]
	}
	s.mu.Unlock()
	return s.next()
}

// Claim hands the board's frames to w until the returned function is
// called, as a serial port's Claim does.
func (s *SerialService) Claim(w io.Writer) func() {
	s.mu.Lock()
	s.gen++
	gen := s.gen
	s.out = w
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		if s.gen == gen {
			s.out = nil
		}
		s.mu.Unlock()
	}
}

// notified frames a notification as the board would have sent it down a
// serial line. With nobody holding the stream it goes nowhere, as a
// companion's output does with no app connected.
func (s *SerialService) notified(b []byte) {
	s.mu.Lock()
	w, asked := s.out, s.asked
	s.mu.Unlock()
	if ends(b) {
		// Not from here: this runs on the link's own reader, which the write
		// may be waiting for.
		go s.answered(asked)
	}
	if w == nil {
		return
	}
	_, _ = w.Write(append([]byte{'>', byte(len(b)), byte(len(b) >> 8)}, b...))
}

// mustUUID reads a UUID written the usual way, most significant first.
func mustUUID(s string) UUID {
	b, err := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
	if err != nil || len(b) != 16 {
		panic("bluetooth: bad UUID " + s)
	}
	var u UUID
	for i := range u {
		u[i] = b[15-i]
	}
	return u
}
