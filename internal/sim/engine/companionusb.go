package engine

import (
	"strings"

	"github.com/MeshBench/meshbench/internal/mesh/companion/usbip"
)

// usbLink is a node offered as a USB device. Unplugging needs nothing from
// the host: withdrawing the device ends the host's connection, and its
// virtual controller lets the port go on its own.
type usbLink struct {
	srv *usbip.Server
	id  string
	ser *nodeSerial
	dev *usbip.Device
}

func (u usbLink) Attached() bool { return u.srv.Attached(u.id) }

func (u usbLink) Close() error {
	u.srv.Remove(u.id)
	u.ser.Detach()
	return nil
}

// USB is the device a USB link presents to its host, and nil for the other
// kinds of link.
func (c *CompanionLink) USB() *usbip.Device {
	if u, ok := c.closer.(usbLink); ok {
		return u.dev
	}
	return nil
}

// reattach claims the node's serial again for the device, after its firmware
// has been started again: a board reset is a new process behind the same
// cable, and the claim was on the old one.
func (u usbLink) reattach() { u.ser.Attach(u.dev) }

// Reattach hands a USB link to the node's firmware as it is now, once it has
// been restarted. Nothing for the other kinds of link.
func (c *CompanionLink) Reattach() {
	if u, ok := c.closer.(usbLink); ok {
		u.reattach()
	}
}

// ServeCompanionUSB offers a node as a USB serial device on srv, under the
// USB ids given. Addr names the server and the bus id a host attaches it by.
func (e *Engine) ServeCompanionUSB(name string, srv *usbip.Server, vid, pid uint16) (*CompanionLink, error) {
	return e.ServeUSB(name, srv, &usbip.Device{VID: vid, PID: pid, Maker: "MeshBench",
		Product: "MeshBench " + name, Serial: strings.Map(serialRune, name)})
}

// ServeUSB offers a node on srv as the USB device d describes - its ids, its
// chip, its control-line handler - with the node's serial behind it.
//
// The port is claimed now rather than when a host attaches: it is the cable
// being plugged in, and output the node gives before the host opens the port
// waits for it, as it would in a real CDC device's buffer.
func (e *Engine) ServeUSB(name string, srv *usbip.Server, d *usbip.Device) (*CompanionLink, error) {
	n, err := e.companionNode(name)
	if err != nil {
		return nil, err
	}
	ser := &nodeSerial{eng: e, node: n}
	d.ToNode = ser.Write
	ser.Attach(d)
	id := srv.Add(d)
	return &CompanionLink{Node: name, Kind: "usb", Addr: "usbip://" + srv.Addr() + "/" + id,
		closer: usbLink{srv: srv, id: id, ser: ser, dev: d}}, nil
}

// serialRune keeps a node's name usable as a USB serial number, which hosts
// turn into device paths such as /dev/serial/by-id.
func serialRune(r rune) rune {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-':
		return r
	}
	return '_'
}
