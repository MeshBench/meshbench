package usbip

import "encoding/binary"

// CP210x is the Silicon Labs USB-to-UART bridge a board such as the Heltec V3
// or the T-Beam carries between its USB socket and the chip's UART0: what the
// host sees on those boards is the bridge, not the chip. Its control set is
// vendor requests rather than CDC's - the ones Linux's cp210x driver, the
// Windows driver and a browser's Web Serial on top of either send - and its
// DTR and RTS reach the chip's EN and GPIO0 through the board's reset
// transistors, which is how a flasher puts the chip in its bootloader.
const CP210x = "cp210x"

// The CP210x requests a host sends, from Silicon Labs' AN571.
const (
	cpSetMHS      = 0x07
	cpSetBaudrate = 0x1E
	cpVendor      = 0xFF
	cpGetPartnum  = 0x370B
	cpPartCP2102  = 0x02
)

func (d *Device) cp210xDeviceDescriptor() []byte {
	b := []byte{18, 1, 0x00, 0x02, 0, 0, 0, 64, 0, 0, 0, 0, 0x00, 0x01, 1, 2, 3, 1}
	binary.LittleEndian.PutUint16(b[8:], d.VID)
	binary.LittleEndian.PutUint16(b[10:], d.PID)
	return b
}

// cp210xConfig is one vendor-class interface with a bulk pair on endpoint 1.
var cp210xConfig = []byte{
	9, 2, 32, 0, 1, 1, 0, 0x80, 50,
	9, 4, 0, 0, 2, 0xFF, 0, 0, 2,
	7, 5, 0x81, 0x02, 64, 0, 0,
	7, 5, 0x01, 0x02, 64, 0, 0,
}

// cp210xControl answers the bridge's vendor requests. Reads the bridge would
// answer with its state - comm status, line control, flow - read as zeros,
// which is a quiet line with nothing pending; the part number reads as a
// CP2102, which is what the driver asks to tell the family apart.
func (d *Device) cp210xControl(reqType, req byte, value uint16, length int, data []byte) ([]byte, bool) {
	if reqType&0x60 != 0x40 { // not a vendor request
		return nil, false
	}
	if reqType&0x80 != 0 {
		out := make([]byte, length)
		if req == cpVendor && value == cpGetPartnum && length > 0 {
			out[0] = cpPartCP2102
		}
		return out, true
	}
	switch req {
	case cpSetMHS:
		d.mu.Lock()
		if value&0x0100 != 0 {
			d.dtr = value&0x0001 != 0
		}
		if value&0x0200 != 0 {
			d.rts = value&0x0002 != 0
		}
		dtr, rts := d.dtr, d.rts
		d.mu.Unlock()
		if d.Lines != nil {
			d.Lines(dtr, rts)
		}
	case cpSetBaudrate:
		if d.Baud != nil && len(data) >= 4 {
			d.Baud(binary.LittleEndian.Uint32(data))
		}
	}
	return nil, true
}
