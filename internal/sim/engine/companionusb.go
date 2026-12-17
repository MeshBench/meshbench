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
}

func (u usbLink) Attached() bool { return u.srv.Attached(u.id) }

func (u usbLink) Close() error {
	u.srv.Remove(u.id)
	u.ser.Detach()
	return nil
}

// ServeCompanionUSB offers a node as a USB serial device on srv, under the
// USB ids given. Addr names the server and the bus id a host attaches it by.
//
// The port is claimed now rather than when a host attaches: it is the cable
// being plugged in, and output the node gives before the host opens the port
// waits for it, as it would in a real CDC device's buffer.
func (e *Engine) ServeCompanionUSB(name string, srv *usbip.Server, vid, pid uint16) (*CompanionLink, error) {
	n, err := e.companionNode(name)
	if err != nil {
		return nil, err
	}
	ser := &nodeSerial{eng: e, node: n}
	d := &usbip.Device{VID: vid, PID: pid, Maker: "MeshBench", Product: "MeshBench " + name,
		Serial: strings.Map(serialRune, name), ToNode: ser.Write}
	ser.Attach(d)
	id := srv.Add(d)
	return &CompanionLink{Node: name, Kind: "usb", Addr: "usbip://" + srv.Addr() + "/" + id,
		closer: usbLink{srv: srv, id: id, ser: ser}}, nil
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
