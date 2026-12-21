package bluetooth

// Updating an nRF52 board over Bluetooth as Nordic's Secure DFU, the protocol
// of SDK 12 onwards, which Nordic's own secure bootloader and the bootloaders
// built from it speak.
//
// The image goes as objects: one command object holding the init packet,
// then data objects of the size the bootloader names, each created, written,
// checked by the CRC the bootloader reports and executed. A part that
// replaces the bootloader is executed last and leaves the board restarting.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"time"

	"github.com/MeshBench/meshbench/internal/diag"
)

var (
	secureService = UUID16(0xFE59)
	secureControl = mustUUID("8ec90001-f315-4f60-9fb8-838830daea50")
	securePacket  = mustUUID("8ec90002-f315-4f60-9fb8-838830daea50")
)

// The control point's opcodes and object types.
const (
	secureCreate   = 0x01
	secureSetPRN   = 0x02
	secureCRC      = 0x03
	secureExecute  = 0x04
	secureSelect   = 0x06
	secureResponse = 0x60
	secureCommand  = 0x01
	secureData     = 0x02
)

// securePRN is how many packets go before the bootloader reports what it
// holds, which paces the writes to what it can take.
const securePRN = 10

// SecureDFU is a secure bootloader's DFU service on one connection.
type SecureDFU struct {
	att     *ATT
	control uint16
	packet  uint16
	notes   chan []byte
}

// OpenSecureDFU finds a secure bootloader's DFU service and subscribes to its
// control point.
func OpenSecureDFU(att *ATT) (*SecureDFU, error) {
	svcs, err := att.Services()
	if err != nil {
		return nil, err
	}
	for _, s := range svcs {
		if s.UUID != secureService {
			continue
		}
		chars, err := att.Characteristics(s)
		if err != nil {
			return nil, err
		}
		// A bigger MTU carries more of the image in each write; a board that
		// refuses one keeps the default, and the image goes in 20-byte writes.
		_, _ = att.ExchangeMTU(247)
		d := &SecureDFU{att: att, notes: make(chan []byte, 64)}
		var cp *Characteristic
		for i := range chars {
			switch chars[i].UUID {
			case secureControl:
				cp = &chars[i]
				d.control = chars[i].Value
			case securePacket:
				d.packet = chars[i].Value
			}
		}
		if cp == nil || d.packet == 0 {
			continue // an application's buttonless service, not a bootloader
		}
		if err := att.Subscribe(*cp, func(b []byte) {
			diag.Printf("bluetooth", "secure dfu: control point says % X", b)
			d.notes <- append([]byte(nil), b...)
		}); err != nil {
			var ae *AttError
			if errors.As(err, &ae) && ae.NeedsPairing() {
				return nil, ErrNeedsPairing
			}
			return nil, err
		}
		return d, nil
	}
	return nil, fmt.Errorf("%w: it offers no Secure DFU service", ErrNoDFUService)
}

// Send takes the bootloader through one part: its init packet, then its image.
func (d *SecureDFU) Send(p DFUPart, progress func(sent, total int)) error {
	if _, err := d.ask(secureSetPRN, securePRN, 0); err != nil {
		return err
	}
	if _, err := d.ask(secureSelect, secureCommand); err != nil {
		return err
	}
	if err := d.object(secureCommand, p.Init, 0, nil); err != nil {
		return fmt.Errorf("the init packet: %w", err)
	}
	sel, err := d.ask(secureSelect, secureData)
	if err != nil {
		return err
	}
	size := int(binary.LittleEndian.Uint32(sel))
	if size == 0 {
		return errors.New("the bootloader names no size for its data objects")
	}
	for off := 0; off < len(p.Image); off += size {
		end := min(off+size, len(p.Image))
		if err := d.object(secureData, p.Image[:end], off, func(n int) { progress(n, len(p.Image)) }); err != nil {
			return fmt.Errorf("the image at byte %d: %w", off, err)
		}
	}
	progress(len(p.Image), len(p.Image))
	return nil
}

// object creates, fills, checks and executes the object holding all[start:].
// The CRC the bootloader reports covers everything of this kind sent so far,
// so it is checked against all of it.
func (d *SecureDFU) object(kind byte, all []byte, start int, progress func(int)) error {
	part := all[start:]
	create := []byte{secureCreate, kind, 0, 0, 0, 0}
	binary.LittleEndian.PutUint32(create[2:], uint32(len(part)))
	if _, err := d.ask(create...); err != nil {
		return err
	}
	chunk := max(d.att.MTU()-3, dfuChunk)
	for i, n := 0, 0; i < len(part); i += chunk {
		end := min(i+chunk, len(part))
		if err := d.att.WriteCommand(d.packet, part[i:end]); err != nil {
			return err
		}
		if n++; kind == secureData && n%securePRN == 0 && end < len(part) {
			if err := d.receipt(); err != nil {
				return err
			}
			if progress != nil {
				progress(start + end)
			}
		}
	}
	got, err := d.ask(secureCRC)
	if err != nil {
		return err
	}
	if len(got) < 8 {
		return fmt.Errorf("the bootloader's CRC answer is %d bytes long", len(got))
	}
	offset, crc := binary.LittleEndian.Uint32(got), binary.LittleEndian.Uint32(got[4:])
	if want := crc32.ChecksumIEEE(all); int(offset) != len(all) || crc != want {
		return fmt.Errorf("the bootloader holds %d bytes with CRC %08X where %d with %08X were sent",
			offset, crc, len(all), want)
	}
	_, err = d.ask(secureExecute)
	return err
}

// ask writes an opcode to the control point and returns what its answer
// carries after the result.
func (d *SecureDFU) ask(op ...byte) ([]byte, error) {
	if err := d.att.Write(d.control, op); err != nil {
		return nil, fmt.Errorf("opcode %d: %w", op[0], err)
	}
	for {
		select {
		case b := <-d.notes:
			if len(b) < 3 || b[0] != secureResponse {
				return nil, fmt.Errorf("the bootloader answered % X to opcode %d", b, op[0])
			}
			if b[1] != op[0] {
				continue // a late receipt, which is a CRC answer by its shape
			}
			if b[2] != 1 {
				return nil, fmt.Errorf("the bootloader refused opcode %d: %s", op[0], secureStatus(b[2:]))
			}
			return b[3:], nil
		case <-time.After(dfuWait):
			return nil, fmt.Errorf("the bootloader did not answer opcode %d", op[0])
		}
	}
}

// receipt waits for the report the bootloader sends every securePRN packets.
func (d *SecureDFU) receipt() error {
	select {
	case b := <-d.notes:
		if len(b) < 3 || b[0] != secureResponse || b[1] != secureCRC || b[2] != 1 {
			return fmt.Errorf("the bootloader answered % X where it owed a receipt", b)
		}
		return nil
	case <-time.After(dfuWait):
		return errors.New("the bootloader stopped confirming what it received")
	}
}

// secureStatus is a refusal in words: the result code and, for an extended
// error, the code after it.
func secureStatus(b []byte) string {
	switch b[0] {
	case 0x02:
		return "the opcode is not supported"
	case 0x03:
		return "a parameter is invalid"
	case 0x04:
		return "it has no room for it"
	case 0x05:
		return "the object is invalid"
	case 0x07:
		return "the object type is not supported"
	case 0x08:
		return "the operation is not permitted in this state"
	case 0x0A:
		return "the operation failed"
	case 0x0B:
		if len(b) > 1 {
			return secureExtended(b[1])
		}
	}
	return fmt.Sprintf("result %d", b[0])
}

// secureExtended is Nordic's extended error in words: mostly an init packet
// the bootloader will not accept, which is the refusal people meet.
func secureExtended(c byte) string {
	switch c {
	case 0x02:
		return "the init packet does not parse"
	case 0x03:
		return "the init packet is not signed, and this bootloader takes only signed ones"
	case 0x04:
		return "the init packet is for a different hardware version"
	case 0x05:
		return "the init packet's firmware version is lower than the installed one"
	case 0x06:
		return "the init packet's SoftDevice requirement does not match what the board holds"
	case 0x07:
		return "the image is too large for the board"
	case 0x08:
		return "the image's hash does not match its init packet"
	case 0x09:
		return "the init packet asks for a hash this bootloader does not have"
	case 0x0A:
		return "the init packet asks for a signature this bootloader does not have"
	case 0x0B:
		return "the image's signature does not verify: it was not signed with the key this bootloader trusts"
	case 0x0C:
		return "the board does not have room for the new image beside the old"
	}
	return fmt.Sprintf("extended error %d", c)
}
