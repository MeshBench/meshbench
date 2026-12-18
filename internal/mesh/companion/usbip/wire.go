// Package usbip serves a simulated node as a USB serial device over USB/IP,
// the protocol Linux's vhci-hcd and Windows's usbip-win2 attach devices from.
// Attached, the operating system sees a real CDC-ACM device, so a browser's
// Web Serial, a vendor flasher or a companion app opens it exactly as it would
// a board on a cable. A pseudo-terminal cannot do this: Web Serial lists only
// serial devices with hardware behind them.
package usbip

import (
	"encoding/binary"
	"io"
)

// The protocol's constants, from the kernel's Documentation/usb/usbip_protocol.
const (
	version      = 0x0111
	opReqDevlist = 0x8005
	opRepDevlist = 0x0005
	opReqImport  = 0x8003
	opRepImport  = 0x0003

	cmdSubmit = 1
	cmdUnlink = 2
	retSubmit = 3
	retUnlink = 4

	dirOut = 0
	dirIn  = 1

	// Linux errno values the kernel expects back, negated.
	errPipe      = -32  // EPIPE: a stall, for a request this device does not answer
	errConnReset = -104 // ECONNRESET: an URB unlinked before it completed

	// A device record, and the row a devlist adds after it per interface.
	deviceRecordBytes = 312
	interfaceBytes    = 4
)

// header is the 48-byte head of every URB-phase message.
type header struct {
	Command, Seq, DevID, Dir, EP uint32
	// For CMD_SUBMIT: flags, buffer length, start frame, packets, interval.
	// For CMD_UNLINK the first is the seqnum being unlinked.
	A, B, C, D, E uint32
	Setup         [8]byte
}

func readHeader(r io.Reader) (header, error) {
	var b [48]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return header{}, err
	}
	u := func(i int) uint32 { return binary.BigEndian.Uint32(b[i:]) }
	h := header{Command: u(0), Seq: u(4), DevID: u(8), Dir: u(12), EP: u(16),
		A: u(20), B: u(24), C: u(28), D: u(32), E: u(36)}
	copy(h.Setup[:], b[40:48])
	return h, nil
}

// reply is a RET_SUBMIT or RET_UNLINK, with the data an IN transfer carries.
func reply(command, seq uint32, status int32, data []byte, packets uint32) []byte {
	b := make([]byte, 48, 48+len(data))
	be := binary.BigEndian
	be.PutUint32(b[0:], command)
	be.PutUint32(b[4:], seq)
	be.PutUint32(b[20:], uint32(status))
	if command == retSubmit {
		be.PutUint32(b[24:], uint32(len(data)))
		be.PutUint32(b[32:], packets)
	}
	return append(b, data...)
}

// deviceRecord is the usbip_usb_device a devlist and an import both describe a
// device with: 312 bytes, then for a devlist one 4-byte row per interface.
func deviceRecord(busid string, busnum, devnum uint32, d *Device, withIfaces bool) []byte {
	b := make([]byte, deviceRecordBytes, deviceRecordBytes+2*interfaceBytes)
	copy(b[0:256], "/sys/devices/meshbench/"+busid)
	copy(b[256:288], busid)
	be := binary.BigEndian
	be.PutUint32(b[288:], busnum)
	be.PutUint32(b[292:], devnum)
	be.PutUint32(b[296:], 2) // full speed
	be.PutUint16(b[300:], d.VID)
	be.PutUint16(b[302:], d.PID)
	be.PutUint16(b[304:], 0x0100)
	if d.Chip == CP210x {
		b[306], b[307], b[308] = 0, 0, 0 // classed by its interface
		b[309], b[310], b[311] = 1, 1, 1 // configuration 1 of 1, one interface
		if withIfaces {
			b = append(b, 0xFF, 0x00, 0x00, 0)
		}
		return b
	}
	b[306], b[307], b[308] = 0x02, 0, 0 // a CDC device
	b[309], b[310], b[311] = 1, 1, 2    // configuration 1 of 1, two interfaces
	if withIfaces {
		b = append(b, 0x02, 0x02, 0x01, 0, 0x0A, 0x00, 0x00, 0)
	}
	return b
}
