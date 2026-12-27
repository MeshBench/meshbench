package bluetooth

import (
	"bufio"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"time"
)

// Controller is an ESP32's Bluetooth controller, played at HCI. Espressif's
// own drives radio hardware nobody has documented, so the emulator sends the
// host's calls into it here instead, as H4 packets on a socket: this answers
// what Bluedroid asks at start-up, keeps the advertisement it sets, and is
// the phone's side of the one connection the workbench makes.
//
// The air between the two is not modelled: a connection is made the moment
// the workbench asks for one, and the link encryption a real controller does
// is taken as done, as the Wi-Fi model takes the hardware's.
type Controller struct {
	ln      net.Listener
	path    string
	address [6]byte

	mu          sync.Mutex
	wmu         sync.Mutex
	conn        net.Conn
	advertising bool
	ownRandom   bool
	random      [6]byte
	private     privacy
	// enhanced is a host that asked for LE Enhanced Connection Complete.
	enhanced bool
	advData  []byte
	scanData []byte
	link     *hciLink
}

// ListenHCI waits for the emulator's side of the controller on a socket at
// path. address is the board's own, which the host reads at start-up.
func ListenHCI(path string, address [6]byte) (*Controller, error) {
	_ = os.Remove(path)
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "unix", path)
	if err != nil {
		return nil, err
	}
	c := &Controller{ln: ln, path: path, address: address}
	go c.accept()
	return c, nil
}

// Path is where the emulator connects.
func (c *Controller) Path() string { return c.path }

// Close stops listening and ends any connection.
func (c *Controller) Close() error {
	c.drop(errors.New("bluetooth: the board stopped"))
	err := c.ln.Close()
	_ = os.Remove(c.path)
	return err
}

// OffersSerial reads the board's advert and what it answers a scan with.
func (c *Controller) OffersSerial() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return bytes.Contains(c.advData, uartService[:]) || bytes.Contains(c.scanData, uartService[:])
}

// accept takes each connection the emulator makes. A board that restarts
// connects again, and the newest connection is the board.
func (c *Controller) accept() {
	for {
		conn, err := c.ln.Accept()
		if err != nil {
			return
		}
		c.drop(errors.New("bluetooth: the board restarted"))
		c.mu.Lock()
		c.conn = conn
		c.mu.Unlock()
		go c.serve(conn)
	}
}

// drop forgets the board's state, as a reset of its controller would.
func (c *Controller) drop(why error) {
	c.mu.Lock()
	link := c.link
	c.link, c.advertising, c.advData, c.scanData = nil, false, nil, nil
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
	}
	c.mu.Unlock()
	if link != nil {
		link.end(why)
	}
}

func (c *Controller) serve(conn net.Conn) {
	r := bufio.NewReader(conn)
	for {
		kind, err := r.ReadByte()
		if err != nil {
			return
		}
		switch kind {
		case 0x01: // command: opcode, length
			var h [3]byte
			if _, err := io.ReadFull(r, h[:]); err != nil {
				return
			}
			p := make([]byte, h[2])
			if _, err := io.ReadFull(r, p); err != nil {
				return
			}
			c.command(binary.LittleEndian.Uint16(h[:]), p)
		case 0x02: // ACL data: handle and flags, length
			var h [4]byte
			if _, err := io.ReadFull(r, h[:]); err != nil {
				return
			}
			p := make([]byte, binary.LittleEndian.Uint16(h[2:]))
			if _, err := io.ReadFull(r, p); err != nil {
				return
			}
			c.acl(binary.LittleEndian.Uint16(h[:]), p)
		default:
			return
		}
	}
}

// event sends one HCI event to the host.
func (c *Controller) event(code byte, params ...byte) {
	c.write(append([]byte{0x04, code, byte(len(params))}, params...))
}

func (c *Controller) write(b []byte) {
	c.mu.Lock()
	conn := c.conn
	c.mu.Unlock()
	if conn == nil {
		return
	}
	c.wmu.Lock()
	_, _ = conn.Write(b)
	c.wmu.Unlock()
}

// acl hands the host's data to the connection and says it is sent, which the
// host's flow control waits for before it sends more.
func (c *Controller) acl(hf uint16, p []byte) {
	c.mu.Lock()
	link := c.link
	c.mu.Unlock()
	handle := hf & 0x0fff
	if link != nil && link.handle == handle {
		llid := byte(2)
		if hf>>12&3 == 1 {
			llid = 1
		}
		link.deliver(llid, p)
	}
	c.event(0x13, 1, byte(handle), byte(handle>>8), 1, 0)
}

// Dial waits for the board to advertise, then connects as a phone would.
func (c *Controller) Dial(ctx context.Context) (*Central, error) {
	for {
		c.mu.Lock()
		ready := c.advertising && c.conn != nil && c.link == nil
		if ready {
			adv := Advert{Data: c.advData}
			adv.Address, adv.Random = c.advertised()
			link := &hciLink{c: c, handle: 1, done: make(chan struct{}), ltk: make(chan []byte, 1)}
			c.link, c.advertising = link, false
			c.mu.Unlock()
			c.connected(link)
			return newCentral(link, adv, true), nil
		}
		c.mu.Unlock()
		if ctx.Err() != nil {
			return nil, errors.New("bluetooth: the board is not advertising")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// connected is LE Connection Complete: the board the peripheral, the
// workbench's random address the central, 30 ms apart.
func (c *Controller) connected(l *hciLink) {
	c.mu.Lock()
	enhanced, local := c.enhanced, [6]byte{}
	if c.private.own && c.private.ready {
		local = c.private.resolvable
	}
	c.mu.Unlock()
	p := []byte{0x01, 0x00, byte(l.handle), byte(l.handle >> 8), 0x01, 0x01}
	p = append(p, centralAddress[:]...)
	if enhanced { // the same, with each end's private address where it has one
		p[0] = 0x0a
		p = append(append(p, local[:]...), make([]byte, 6)...)
	}
	p = append(p, 0x18, 0x00, 0x00, 0x00, 0x48, 0x00, 0x00)
	c.event(0x3e, p...)
}

// leEncrypt is the AES the host asks the controller for. HCI carries the key,
// the block and the answer least significant byte first; AES wants them the
// other way round.
func leEncrypt(p []byte) []byte {
	if len(p) < 32 {
		return make([]byte, 16)
	}
	key, block := reversed(p[:16]), reversed(p[16:32])
	b, _ := aes.NewCipher(key)
	out := make([]byte, 16)
	b.Encrypt(out, block)
	return reversed(out)
}

func reversed(b []byte) []byte {
	out := make([]byte, len(b))
	for i, v := range b {
		out[len(b)-1-i] = v
	}
	return out
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}
