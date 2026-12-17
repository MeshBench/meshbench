package bluetooth

import (
	"bytes"
	"errors"
	"sync"
	"time"
)

// hciLink is the connection as an ESP32's host sees it: data in ACL packets
// on one handle, and encryption a matter of the host handing over the key.
type hciLink struct {
	c      *Controller
	handle uint16
	ltk    chan []byte

	mu     sync.Mutex
	onData func(llid byte, payload []byte)
	done   chan struct{}
	err    error
}

func (l *hciLink) setOnData(fn func(llid byte, payload []byte)) {
	l.mu.Lock()
	l.onData = fn
	l.mu.Unlock()
}

func (l *hciLink) deliver(llid byte, p []byte) {
	l.mu.Lock()
	fn := l.onData
	l.mu.Unlock()
	if fn != nil {
		fn(llid, p)
	}
}

// Queue sends a start or a continuation, as the packet boundary flag says
// to the host.
func (l *hciLink) Queue(llid byte, payload []byte) {
	flags := uint16(2) << 12
	if llid == 1 {
		flags = 1 << 12
	}
	hf := l.handle | flags
	b := []byte{0x02, byte(hf), byte(hf >> 8), byte(len(payload)), byte(len(payload) >> 8)}
	l.c.write(append(b, payload...))
}

// Encrypt asks the host for the key it holds for this link, as the board's
// controller does when a phone starts encryption, and checks it is the one
// the pairing produced. HCI carries the key least significant byte first,
// which is how the pairing here keeps it too.
func (l *hciLink) Encrypt(key [16]byte) error {
	h := []byte{byte(l.handle), byte(l.handle >> 8)}
	l.c.event(0x3e, append(append([]byte{0x05}, h...), make([]byte, 10)...)...)
	select {
	case got := <-l.ltk:
		switch {
		case got == nil:
			l.c.event(0x08, append(append([]byte{0x06}, h...), 0)...)
			return errors.New("bluetooth: the board has no key for this connection")
		case !bytes.Equal(got, key[:]):
			l.c.event(0x08, append(append([]byte{0x06}, h...), 0)...)
			return errors.New("bluetooth: the board's key is not the one the pairing made")
		}
		l.c.event(0x08, append(append([]byte{0}, h...), 1)...)
		return nil
	case <-l.done:
		return l.Err()
	case <-time.After(10 * time.Second):
		return errors.New("bluetooth: the board never gave its key")
	}
}

// Done is closed when the link ends; Err says why.
func (l *hciLink) Done() <-chan struct{} { return l.done }

// Err is why the link ended, once Done is closed.
func (l *hciLink) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// Close ends the connection as a phone that walks away does: remote user
// terminated.
func (l *hciLink) Close() {
	l.c.disconnected(l.handle, 0x13, ErrClosed)
}

func (l *hciLink) end(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return
	}
	l.err = err
	close(l.done)
}
