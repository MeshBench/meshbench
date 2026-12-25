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
	cpSetLineCtl  = 0x03
	cpGetLineCtl  = 0x04
	cpSetMHS      = 0x07
	cpGetChars    = 0x0E
	cpGetProps    = 0x0F
	cpSetFlow     = 0x13
	cpGetFlow     = 0x14
	cpSetChars    = 0x19
	cpGetBaudrate = 0x1D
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

// cp210xProps is GET_PROPS: what the bridge says it can do, laid out as
// Windows' own COMMPROP. The Windows driver reads it before anything else and
// checks the speed it is about to set against the maximum here, so a bridge
// that answers zeros never starts.
func cp210xProps() []byte {
	const (
		maxBaud = 921600
		name    = "CP2102"
	)
	b := make([]byte, 60, 60+2*len(name)+2)
	binary.LittleEndian.PutUint16(b[2:], 0x0100) // version
	binary.LittleEndian.PutUint32(b[4:], 1)      // a serial service
	binary.LittleEndian.PutUint32(b[12:], 640)   // transmit queue
	binary.LittleEndian.PutUint32(b[16:], 576)   // receive queue
	binary.LittleEndian.PutUint32(b[20:], maxBaud)
	binary.LittleEndian.PutUint32(b[24:], 1)          // RS-232
	binary.LittleEndian.PutUint32(b[28:], 0x3F)       // the lines, parity check, XON and XOFF
	binary.LittleEndian.PutUint32(b[32:], 0x7F)       // every parameter settable
	binary.LittleEndian.PutUint32(b[36:], 0x1007FFFF) // the usual speeds, and any other
	binary.LittleEndian.PutUint16(b[40:], 0x000F)     // 5 to 8 data bits
	binary.LittleEndian.PutUint16(b[42:], 0x1F07)     // each stop bit and parity
	for _, c := range name + "\x00" {
		b = binary.LittleEndian.AppendUint16(b, uint16(c))
	}
	binary.LittleEndian.PutUint16(b, uint16(len(b)))
	return b
}

// cp210xReads pairs each request that reads a setting with the one that sets
// it: the bridge gives back what it was last told.
var cp210xReads = map[byte]byte{
	cpGetLineCtl: cpSetLineCtl, cpGetFlow: cpSetFlow, cpGetChars: cpSetChars, cpGetBaudrate: cpSetBaudrate,
}

// cp210xControl answers the bridge's vendor requests. Settings read back
// as they were set, and what is left - comm status, modem status - as zeros,
// which is a quiet line with nothing pending; the part number reads as a
// CP2102, which is what the driver asks to tell the family apart.
func (d *Device) cp210xControl(reqType, req byte, value uint16, length int, data []byte) ([]byte, bool) {
	if reqType&0x60 != 0x40 { // not a vendor request
		return nil, false
	}
	if reqType&0x80 != 0 {
		out := make([]byte, length)
		switch {
		case req == cpVendor && value == cpGetPartnum && length > 0:
			out[0] = cpPartCP2102
		case req == cpGetProps:
			// Shorter than the host allows for, as a real one is.
			return out[:copy(out, cp210xProps())], true
		case cp210xReads[req] != 0:
			d.mu.Lock()
			copy(out, d.set[cp210xReads[req]])
			d.mu.Unlock()
		}
		return out, true
	}
	d.mu.Lock()
	if d.set == nil {
		d.set = map[byte][]byte{}
	}
	if d.set[req] = append([]byte(nil), data...); req == cpSetLineCtl {
		d.set[req] = binary.LittleEndian.AppendUint16(nil, value)
	}
	d.mu.Unlock()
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
