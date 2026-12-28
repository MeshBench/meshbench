package bluetooth

import (
	"encoding/binary"
	"errors"
	"github.com/MeshBench/meshbench/internal/diag"
)

// What the controller says about itself when the host asks, which is what
// decides how the host drives it. It is a Bluetooth 5.0 LE controller and
// nothing more: BR/EDR is not offered, so a host built for both keeps to LE.
var (
	// LE supported, BR/EDR not, and a second page of features.
	localFeatures = []byte{0, 0, 0, 0, 0x60, 0, 0, 0x80}
	// Feature page 1: LE supported by the host, which a host built for both
	// BR/EDR and LE (the original ESP32's) reads before it starts LE at all.
	hostFeatures = []byte{0x02, 0, 0, 0, 0, 0, 0, 0}
	// Encryption and data length extension.
	leFeatures = []byte{0x21, 0, 0, 0, 0, 0, 0, 0}
)

const (
	vendorGroup       = 0x3f
	unknownCommand    = 0x01
	unknownConnection = 0x02
)

// supportedCommands says every command is supported except the two that
// would move LE Secure Connections' elliptic curve into the controller:
// Bluedroid then does it in software, and this controller has none to give.
func supportedCommands() []byte {
	b := make([]byte, 64)
	for i := range b {
		b[i] = 0xff
	}
	b[34] &^= 0x06
	return b
}

// command answers one HCI command. Most answer at once with Command
// Complete; those that take the air's time answer with Command Status, then
// with their own event.
func (c *Controller) command(op uint16, p []byte) {
	diag.Printf("bluetooth", "hci command %04x %x", op, p)
	ok := []byte{0}
	switch op {
	case 0x0c35: // Host Number Of Completed Packets, which is never answered
		return
	case 0x0c03: // Reset
		c.mu.Lock()
		link := c.link
		c.link, c.advertising, c.advData, c.scanData = nil, false, nil, nil
		c.private, c.enhanced = privacy{}, false
		c.mu.Unlock()
		if link != nil {
			link.end(errors.New("bluetooth: the board reset its Bluetooth"))
		}
	case 0x1001: // Read Local Version Information: 5.0, Espressif
		ok = append(ok, 9, 0, 0, 9, 0xe5, 0x02, 0, 0)
	case 0x1002:
		ok = append(ok, supportedCommands()...)
	case 0x1003:
		ok = append(ok, localFeatures...)
	case 0x1004: // Read Local Extended Features: two pages
		if len(p) > 0 && p[0] == 1 {
			ok = append(append(ok, 1, 1), hostFeatures...)
		} else {
			ok = append(append(ok, 0, 1), localFeatures...)
		}
	case 0x1005: // Read Buffer Size
		ok = append(ok, 0xfd, 0x03, 0, 8, 0, 0, 0)
	case 0x1009:
		ok = append(ok, c.address[:]...)
	case 0x0c14: // Read Local Name
		ok = append(ok, make([]byte, 248)...)
	case 0x2002: // LE Read Buffer Size: 251 bytes, ten packets
		ok = append(ok, 251, 0, 10)
	case 0x2003:
		ok = append(ok, leFeatures...)
	case 0x2007: // LE Read Advertising Channel Tx Power
		ok = append(ok, 9)
	case 0x200f, 0x202a: // filter accept list, resolving list
		ok = append(ok, 12)
	case 0x201c: // LE Read Supported States
		ok = append(ok, 0xff, 0xff, 0xff, 0xff, 0xff, 0x03, 0, 0)
	case 0x202f: // LE Read Maximum Data Length
		ok = append(ok, 251, 0, 0x48, 0x08, 251, 0, 0x48, 0x08)
	case 0x2023: // LE Read Suggested Default Data Length
		ok = append(ok, 27, 0, 0x48, 0x01)
	case 0x2018: // LE Rand
		ok = append(ok, randomBytes(8)...)
	case 0x2017: // LE Encrypt
		ok = append(ok, leEncrypt(p)...)
	case 0x2005: // LE Set Random Address
		c.mu.Lock()
		copy(c.random[:], p)
		c.mu.Unlock()
	case 0x2006: // LE Set Advertising Parameters: whose address it uses
		c.advertisingParameters(p)
	case 0x2001: // LE Set Event Mask
		c.mu.Lock()
		c.enhanced = len(p) > 1 && p[1]&0x02 != 0
		c.mu.Unlock()
	case 0x2027:
		c.addResolving(p)
	case 0x202c: // LE Read Local Resolvable Address
		ok = c.localResolvable()
	case 0x2008: // LE Set Advertising Data
		c.mu.Lock()
		if len(p) > 0 && int(p[0]) < len(p) {
			c.advData = append([]byte(nil), p[1:1+int(p[0])]...)
		}
		c.mu.Unlock()
	case 0x2009: // LE Set Scan Response Data
		c.mu.Lock()
		if len(p) > 0 && int(p[0]) < len(p) {
			c.scanData = append([]byte(nil), p[1:1+int(p[0])]...)
		}
		c.mu.Unlock()
	case 0x200a: // LE Set Advertising Enable
		c.mu.Lock()
		c.advertising = len(p) > 0 && p[0] == 1 && c.link == nil
		c.mu.Unlock()
	case 0x201a, 0x201b: // LTK Request Reply, and the negative one
		// The key is handed on once this command is answered: the other end
		// is waiting for it, and encryption reported on before the reply is
		// complete is an order no controller sends and a host need not take.
		defer c.ltkReply(op, p)
		ok = append(ok, handleOf(p)...)
	case 0x2022: // LE Set Data Length
		ok = append(ok, handleOf(p)...)
	default:
		if c.statusThenEvent(op, p) {
			return
		}
		// A maker's own command is unknown here, and has to be answered so.
		// Told it was done, with no answer in it, NimBLE takes the
		// controller to be broken and resets it, for ever.
		if op>>10 == vendorGroup {
			ok[0] = unknownCommand
		}
	}
	c.event(0x0e, append([]byte{1, byte(op), byte(op >> 8)}, ok...)...)
}

// statusThenEvent answers the commands that report later: it says the
// command was taken, then does what the air would have.
func (c *Controller) statusThenEvent(op uint16, p []byte) bool {
	h := handleOf(p)
	switch op {
	case 0x0406, 0x041d, 0x2013, 0x2016, 0x2032:
	default:
		return false
	}
	c.event(0x0f, 0, 1, byte(op), byte(op>>8))
	switch op {
	case 0x0406: // Disconnect
		reason := byte(0x13)
		if len(p) > 2 {
			reason = p[2]
		}
		c.disconnected(binary.LittleEndian.Uint16(h), reason,
			errors.New("bluetooth: the board ended the connection"))
	case 0x041d: // Read Remote Version Information
		c.event(0x0c, append(append([]byte{0}, h...), 9, 0xff, 0xff, 0, 0)...)
	case 0x2013: // LE Connection Update: granted as asked
		if len(p) >= 10 {
			c.event(0x3e, append(append([]byte{0x03, 0}, h...), p[4], p[5], p[6], p[7], p[8], p[9])...)
		}
	case 0x2016: // LE Read Remote Features
		c.event(0x3e, append(append([]byte{0x04, 0}, h...), leFeatures...)...)
	case 0x2032: // LE Set PHY: staying on 1M
		c.event(0x3e, append(append([]byte{0x0c, 0}, h...), 1, 1)...)
	}
	return true
}

// disconnected ends the connection with Disconnection Complete.
func (c *Controller) disconnected(handle uint16, reason byte, why error) {
	c.mu.Lock()
	link := c.link
	if link != nil && link.handle == handle {
		c.link = nil
	} else {
		link = nil
	}
	c.mu.Unlock()
	c.event(0x05, 0, byte(handle), byte(handle>>8), reason)
	if link != nil {
		link.end(why)
	}
}

func (c *Controller) ltkReply(op uint16, p []byte) {
	c.mu.Lock()
	link := c.link
	c.mu.Unlock()
	if link == nil {
		return
	}
	var key []byte
	if op == 0x201a && len(p) >= 18 {
		key = append([]byte(nil), p[2:18]...)
	}
	select {
	case link.ltk <- key:
	default:
	}
}

func handleOf(p []byte) []byte {
	if len(p) < 2 {
		return []byte{0, 0}
	}
	return []byte{p[0], p[1] & 0x0f}
}
