// Package bluetooth is the other end of an emulated nRF52 board's Bluetooth:
// the phone, or the DFU tool, played by the workbench.
//
// The board's radio model (tools/renode/peripherals/NRF52840_BluetoothRadio)
// keeps the datasheet's timing and hands its frames to MeshBenchBleAir, which
// dials the loopback port an Air listens on. Everything above the radio - the
// central's link layer, L2CAP, ATT and pairing - is here, so a script sees
// the same connection the window does, and nothing about it needs a Bluetooth
// adapter on the computer running MeshBench.
//
// The central sends one packet per connection event and waits for the
// board's reply before the next, so it never has to answer inside the
// 150 us a link layer allows: the radio model holds each frame until the
// board's next receive window on its access address.
package bluetooth

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
)

// Frame is one packet on air: its access address and the PDU after it,
// header first. Channel is the Bluetooth channel the board sent it on.
type Frame struct {
	Channel int
	Micros  uint64
	Access  uint32
	PDU     []byte
}

// Air is the loopback listener one board's radio dials.
type Air struct {
	ln net.Listener

	mu     sync.Mutex
	conn   net.Conn
	w      *bufio.Writer
	frames chan Frame
	err    error
}

// backlog is how many frames wait for a reader before the oldest go. The
// board advertises every 100 ms or so whether anybody listens or not, and a
// reader that is busy - waiting for somebody to type a PIN - must not stall
// the board's radio behind a full socket, nor come back to a minute of
// stale adverts.
const backlog = 64

// Listen opens an Air on a free loopback port.
func Listen() (*Air, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("bluetooth: listening for the board's radio: %w", err)
	}
	return &Air{ln: ln}, nil
}

// Port is what the board's air bridge is told to dial.
func (a *Air) Port() int {
	if addr, ok := a.ln.Addr().(*net.TCPAddr); ok {
		return addr.Port
	}
	return 0
}

// Close stops listening and drops the board.
func (a *Air) Close() error {
	a.mu.Lock()
	conn := a.conn
	a.mu.Unlock()
	err := a.ln.Close()
	if conn != nil {
		err = errors.Join(err, conn.Close())
	}
	return err
}

// Accept waits for the board's radio to dial in.
func (a *Air) Accept() error {
	c, err := a.ln.Accept()
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.conn, a.w = c, bufio.NewWriter(c)
	a.frames = make(chan Frame, backlog)
	a.mu.Unlock()
	go a.drain(c, a.frames)
	return nil
}

func (a *Air) drain(c net.Conn, out chan Frame) {
	defer close(out)
	for {
		tag, body, err := readMessage(c)
		if err != nil {
			a.mu.Lock()
			a.err = err
			a.mu.Unlock()
			return
		}
		if tag != 'T' || len(body) < 14 {
			continue
		}
		f := Frame{
			Channel: int(binary.LittleEndian.Uint16(body)),
			Micros:  binary.LittleEndian.Uint64(body[2:]),
			Access:  binary.LittleEndian.Uint32(body[10:]),
			PDU:     body[14:],
		}
		for {
			select {
			case out <- f:
			default:
				select {
				case <-out:
				default:
				}
				continue
			}
			break
		}
	}
}

// Flush drops what the board sent before now.
func (a *Air) Flush() {
	a.mu.Lock()
	frames := a.frames
	a.mu.Unlock()
	for {
		select {
		case <-frames:
		default:
			return
		}
	}
}

// Next reads the next frame the board transmitted.
func (a *Air) Next() (Frame, error) {
	a.mu.Lock()
	frames := a.frames
	a.mu.Unlock()
	if frames == nil {
		return Frame{}, errors.New("bluetooth: the board's radio has not dialled in")
	}
	f, ok := <-frames
	if !ok {
		a.mu.Lock()
		defer a.mu.Unlock()
		return Frame{}, a.err
	}
	return f, nil
}

// Send puts a frame on air for the board's next receive window on its
// access address.
func (a *Air) Send(access uint32, pdu []byte) error {
	body := make([]byte, 4+len(pdu))
	binary.LittleEndian.PutUint32(body, access)
	copy(body[4:], pdu)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.w == nil {
		return errors.New("bluetooth: the board's radio has not dialled in")
	}
	head := []byte{'R', byte(len(body)), byte(len(body) >> 8)}
	if _, err := a.w.Write(head); err != nil {
		return err
	}
	if _, err := a.w.Write(body); err != nil {
		return err
	}
	return a.w.Flush()
}

func readMessage(r io.Reader) (byte, []byte, error) {
	var head [3]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	body := make([]byte, int(head[1])|int(head[2])<<8)
	if _, err := io.ReadFull(r, body); err != nil {
		return 0, nil, err
	}
	return head[0], body, nil
}
