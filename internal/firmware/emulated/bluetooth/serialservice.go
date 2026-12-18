package bluetooth

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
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
	var frames [][]byte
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
		frames = append(frames, append([]byte(nil), s.pending[3:3+n]...))
		s.pending = s.pending[3+n:]
	}
	s.mu.Unlock()
	for _, f := range frames {
		if err := s.att.WriteCommand(s.rx, f); err != nil {
			return fmt.Errorf("bluetooth: sending a companion frame: %w", err)
		}
	}
	return nil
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
	w := s.out
	s.mu.Unlock()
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
