package usbip

import (
	"encoding/binary"
	"sync"
	"sync/atomic"
	"unicode/utf16"
)

// Device is one CDC-ACM serial device: what a USB-to-serial board presents.
//
// Write sends what the host typed to the node; the node's output reaches the
// host through the device's own Write. The control lines and the line coding
// are passed on, because a flasher resets a board into its bootloader with
// them - esptool by toggling DTR and RTS, an nRF52 by opening the port at
// 1200 baud - and a device that swallowed them could never be flashed.
type Device struct {
	VID, PID uint16
	Maker    string
	Product  string
	Serial   string
	// Chip is the USB serial chip presented: empty for a CDC-ACM device -
	// the chip's own USB port - or CP210x or CH9102 for the bridge some boards
	// carry.
	Chip string

	// ToNode carries what the host sent. Required.
	ToNode func([]byte) error
	// FromNode sees what the node says on its way to the host. May be nil.
	FromNode func([]byte)
	// Lines and Baud report the host's control lines and line coding; either
	// may be nil.
	Lines func(dtr, rts bool)
	Baud  func(baud uint32)

	mu     sync.Mutex
	out    []byte // the node's output, waiting for the host to ask
	coding [7]byte
	// dtr and rts are the lines as a CP210x host last set them: it changes
	// them one at a time under a mask, where CDC sends both every time.
	dtr, rts bool
	// set is what a CP210x was last told, by request, to be read back.
	set    map[byte][]byte
	wake   chan struct{}
	closed bool
	muted  atomic.Bool
}

// Mute has the device's port carry nothing either way, as while the chip
// behind it is held in reset. The port itself stays plugged in.
func (d *Device) Mute(on bool) { d.muted.Store(on) }

// Write is the node's serial output, held until the host reads it.
func (d *Device) Write(p []byte) (int, error) {
	if d.muted.Load() {
		return len(p), nil
	}
	if d.FromNode != nil {
		d.FromNode(p)
	}
	d.mu.Lock()
	// Bounded like a UART's buffer: a host that never reads must not grow
	// this for ever. The oldest output goes first, as it would on a cable.
	const max = 256 << 10
	d.out = append(d.out, p...)
	if len(d.out) > max {
		d.out = d.out[len(d.out)-max:]
	}
	w := d.wake
	d.mu.Unlock()
	if w != nil {
		select {
		case w <- struct{}{}:
		default:
		}
	}
	return len(p), nil
}

// dataIn is the endpoint the node's output goes out on: CDC's data
// interface puts it on 2, the CP210x's single interface on 1.
func (d *Device) dataIn() uint32 {
	if d.Chip == CP210x {
		return 1
	}
	return 2
}

// take hands the host up to n bytes of the node's output.
func (d *Device) take(n int) []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	if n > len(d.out) {
		n = len(d.out)
	}
	b := append([]byte(nil), d.out[:n]...)
	d.out = d.out[n:]
	return b
}

func (d *Device) pending() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.out) > 0
}

// The descriptors of a two-interface CDC-ACM device, full speed: a
// communication interface with its notification endpoint, and a data
// interface with a bulk pair.
func (d *Device) deviceDescriptor() []byte {
	b := []byte{18, 1, 0x00, 0x02, 0x02, 0, 0, 64, 0, 0, 0, 0, 0x00, 0x01, 1, 2, 3, 1}
	binary.LittleEndian.PutUint16(b[8:], d.VID)
	binary.LittleEndian.PutUint16(b[10:], d.PID)
	return b
}

var configDescriptor = []byte{
	9, 2, 67, 0, 2, 1, 0, 0x80, 50,
	9, 4, 0, 0, 1, 0x02, 0x02, 0x01, 0,
	5, 0x24, 0x00, 0x10, 0x01,
	5, 0x24, 0x01, 0x00, 0x01,
	4, 0x24, 0x02, 0x02,
	5, 0x24, 0x06, 0, 1,
	7, 5, 0x81, 0x03, 8, 0, 16,
	9, 4, 1, 0, 2, 0x0A, 0, 0, 0,
	7, 5, 0x02, 0x02, 64, 0, 0,
	7, 5, 0x82, 0x02, 64, 0, 0,
}

func stringDescriptor(s string) []byte {
	u := utf16.Encode([]rune(s))
	b := []byte{byte(2 + 2*len(u)), 3}
	for _, c := range u {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return b
}

// control answers one request on endpoint 0: the data for an IN request, or
// ok=false for a stall.
func (d *Device) control(setup [8]byte, data []byte) (reply []byte, ok bool) {
	reqType, req := setup[0], setup[1]
	value := binary.LittleEndian.Uint16(setup[2:])
	length := int(binary.LittleEndian.Uint16(setup[6:]))
	clip := func(b []byte) ([]byte, bool) {
		if len(b) > length {
			b = b[:length]
		}
		return b, true
	}
	if d.Chip == CP210x && reqType&0x60 == 0x40 {
		r, ok := d.cp210xControl(reqType, req, value, length, data)
		if !ok {
			return nil, false
		}
		return clip(r)
	}
	if d.Chip == CH9102 && reqType&0x60 == 0x40 {
		return clip(d.ch9102Control(reqType, req, value, length))
	}
	switch {
	case reqType == 0x80 && req == 6: // GET_DESCRIPTOR
		switch value >> 8 {
		case 1:
			if d.Chip == CP210x {
				return clip(d.cp210xDeviceDescriptor())
			}
			return clip(d.deviceDescriptor())
		case 2:
			if d.Chip == CP210x {
				return clip(cp210xConfig)
			}
			return clip(configDescriptor)
		case 3:
			switch value & 0xff {
			case 0:
				return clip([]byte{4, 3, 0x09, 0x04})
			case 1:
				return clip(stringDescriptor(d.Maker))
			case 2:
				return clip(stringDescriptor(d.Product))
			case 3:
				return clip(stringDescriptor(d.Serial))
			}
		}
		return nil, false
	case reqType&0x80 != 0 && req == 0: // GET_STATUS
		return clip([]byte{0, 0})
	case reqType == 0x80 && req == 8: // GET_CONFIGURATION
		return clip([]byte{1})
	case reqType&0x60 == 0 && reqType&0x80 == 0: // standard OUT: configuration, interface, feature
		return nil, true
	case reqType == 0x21 && req == 0x20: // SET_LINE_CODING
		d.mu.Lock()
		copy(d.coding[:], data)
		d.mu.Unlock()
		if d.Baud != nil && len(data) >= 4 {
			d.Baud(binary.LittleEndian.Uint32(data))
		}
		return nil, true
	case reqType == 0xA1 && req == 0x21: // GET_LINE_CODING
		d.mu.Lock()
		c := d.coding
		d.mu.Unlock()
		return clip(c[:])
	case reqType == 0x21 && req == 0x22: // SET_CONTROL_LINE_STATE
		if d.Lines != nil {
			d.Lines(value&1 != 0, value&2 != 0)
		}
		return nil, true
	case reqType == 0x21:
		return nil, true // the other class requests, such as SEND_BREAK
	}
	return nil, false
}
