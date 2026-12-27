package bluetooth

// Updating an nRF52 board's application over Bluetooth, as Nordic's legacy
// DFU - the protocol of SDK 11, which the Adafruit bootloader and its forks
// speak - and as a phone's DFU app does it.
//
// The board is put into its bootloader's update mode from the bench, and the
// bootloader advertises the service and takes the image: start, the init
// packet, the image in 20-byte writes with a receipt every few, validate,
// then activate and reset.

import (
	"archive/zip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/MeshBench/meshbench/internal/diag"
)

var (
	dfuService = mustUUID("00001530-1212-efde-1523-785feabcd123")
	dfuControl = mustUUID("00001531-1212-efde-1523-785feabcd123")
	dfuPacket  = mustUUID("00001532-1212-efde-1523-785feabcd123")
)

// The control point's opcodes, and the image types a start names: a part of
// an update package is a SoftDevice, a bootloader, both, or an application.
const (
	dfuStart       = 0x01
	dfuInit        = 0x02
	dfuReceive     = 0x03
	dfuValidate    = 0x04
	dfuActivate    = 0x05
	dfuReceiptsReq = 0x08
	dfuResponse    = 0x10
	dfuReceipt     = 0x11
	dfuSoftDevice  = 0x01
	dfuBootloader  = 0x02
	dfuApplication = 0x04
)

// dfuChunk is what each packet carries: the legacy bootloader takes whole
// words, and 20 bytes is what fits the default ATT MTU.
const dfuChunk = 20

// dfuEvery is how many packets go before the bootloader confirms them, and
// so the most it ever holds unwritten. Nordic's SDK 11 transport keeps eight
// packets, and frees each only when its flash write is reported, which waits
// behind whatever Bluetooth events are queued; a bootloader that spends time
// on each packet - Heltec's waits 10 ms on its LED - runs out on the ninth
// when more than eight can be in flight, and answers 10 03 06.
const dfuEvery = 8

// dfuWait is how long one answer may take; erasing the bank before the
// start answer is the slowest of them.
const dfuWait = 60 * time.Second

// DFUPart is one image of an update package, with its init packet and the
// sizes the start announces: a SoftDevice and bootloader go as one image whose
// two lengths the bootloader is told, so it knows where one ends.
type DFUPart struct {
	Type   byte
	Init   []byte
	Image  []byte
	SDSize int
	BLSize int
}

// Name is what the part replaces, in words.
func (p DFUPart) Name() string {
	switch p.Type {
	case dfuSoftDevice | dfuBootloader:
		return "SoftDevice and bootloader"
	case dfuSoftDevice:
		return "SoftDevice"
	case dfuBootloader:
		return "bootloader"
	}
	return "application"
}

// sizes is the start's second half: SoftDevice, bootloader and application
// lengths, the ones this part does not carry left at zero.
func (p DFUPart) sizes() []byte {
	b := make([]byte, 12)
	switch p.Type {
	case dfuApplication:
		binary.LittleEndian.PutUint32(b[8:], uint32(len(p.Image)))
	case dfuBootloader:
		binary.LittleEndian.PutUint32(b[4:], uint32(len(p.Image)))
	case dfuSoftDevice:
		binary.LittleEndian.PutUint32(b[0:], uint32(len(p.Image)))
	default:
		binary.LittleEndian.PutUint32(b[0:], uint32(p.SDSize))
		binary.LittleEndian.PutUint32(b[4:], uint32(p.BLSize))
	}
	return b
}

// DFUPackage is an update package's parts in the order they are sent: what
// the application runs on before the application, as adafruit-nrfutil sends
// them, because a new application may need the new SoftDevice.
type DFUPackage struct {
	Parts []DFUPart
	// Secure is a package made for Nordic's Secure DFU, whose init packets
	// a secure bootloader checks; otherwise it is for the legacy protocol.
	Secure bool
}

// Size is how many bytes the whole package sends.
func (p DFUPackage) Size() int {
	n := 0
	for _, part := range p.Parts {
		n += len(part.Image)
	}
	return n
}

// LeavesNoApplication says whether a board that took the package has nothing
// left to run. A legacy bootloader receives a new bootloader or SoftDevice in
// the space the application was in, so without an application of its own the
// package leaves none. A secure one can keep the application through a new
// bootloader, but not through a new SoftDevice.
func (p DFUPackage) LeavesNoApplication() bool {
	lost := false
	for _, part := range p.Parts {
		if part.Type == dfuApplication {
			return false
		}
		lost = lost || !p.Secure || part.Type&dfuSoftDevice != 0
	}
	return lost
}

// manifestEntry is one image in an adafruit-nrfutil manifest.
type manifestEntry struct {
	Bin    string `json:"bin_file"`
	Dat    string `json:"dat_file"`
	SDSize int    `json:"sd_size"`
	BLSize int    `json:"bl_size"`
}

// ReadDFUPackage reads an adafruit-nrfutil package: the .zip MeshCore
// publishes beside each nRF52 build, or one that replaces a board's
// SoftDevice and bootloader.
func ReadDFUPackage(path string) (DFUPackage, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return DFUPackage{}, fmt.Errorf("%s is not an update package: %w", path, err)
	}
	defer func() { _ = z.Close() }()
	read := func(name string) ([]byte, error) {
		f, err := z.Open(name)
		if err != nil {
			return nil, err
		}
		defer func() { _ = f.Close() }()
		return io.ReadAll(f)
	}
	raw, err := read("manifest.json")
	if err != nil {
		return DFUPackage{}, fmt.Errorf("%s has no manifest.json, so it is not an update package", path)
	}
	var m struct {
		Manifest struct {
			SoftDeviceBootloader *manifestEntry `json:"softdevice_bootloader"`
			SoftDevice           *manifestEntry `json:"softdevice"`
			Bootloader           *manifestEntry `json:"bootloader"`
			Application          *manifestEntry `json:"application"`
		} `json:"manifest"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return DFUPackage{}, fmt.Errorf("%s: its manifest does not read: %w", path, err)
	}
	var p DFUPackage
	for _, e := range []struct {
		entry *manifestEntry
		kind  byte
	}{
		{m.Manifest.SoftDeviceBootloader, dfuSoftDevice | dfuBootloader},
		{m.Manifest.SoftDevice, dfuSoftDevice},
		{m.Manifest.Bootloader, dfuBootloader},
		{m.Manifest.Application, dfuApplication},
	} {
		if e.entry == nil {
			continue
		}
		part := DFUPart{Type: e.kind, SDSize: e.entry.SDSize, BLSize: e.entry.BLSize}
		if part.Init, err = read(e.entry.Dat); err != nil {
			return DFUPackage{}, fmt.Errorf("%s: %w", path, err)
		}
		if part.Image, err = read(e.entry.Bin); err != nil {
			return DFUPackage{}, fmt.Errorf("%s: %w", path, err)
		}
		if secure := secureInit(part.Init); len(p.Parts) == 0 {
			p.Secure = secure
		} else if secure != p.Secure {
			return DFUPackage{}, fmt.Errorf("%s mixes legacy and Secure DFU init packets", path)
		}
		p.Parts = append(p.Parts, part)
	}
	if len(p.Parts) == 0 {
		return DFUPackage{}, fmt.Errorf("%s names no image to send", path)
	}
	return p, nil
}

// ErrNoDFUService is a board that is advertising but offers no update
// service of the protocol asked for.
var ErrNoDFUService = errors.New("bluetooth: the board is not in its bootloader's update mode")

// DFU is the DFU service on one connection.
type DFU struct {
	att     *ATT
	control uint16
	packet  uint16
	notes   chan []byte
}

// OpenDFU finds the DFU service and subscribes to its control point.
func OpenDFU(att *ATT) (*DFU, error) {
	svcs, err := att.Services()
	if err != nil {
		return nil, err
	}
	for _, s := range svcs {
		if s.UUID != dfuService {
			continue
		}
		chars, err := att.Characteristics(s)
		if err != nil {
			return nil, err
		}
		d := &DFU{att: att, notes: make(chan []byte, 64)}
		var cp *Characteristic
		for i := range chars {
			switch chars[i].UUID {
			case dfuControl:
				cp = &chars[i]
				d.control = chars[i].Value
			case dfuPacket:
				d.packet = chars[i].Value
			}
		}
		if cp == nil || d.packet == 0 {
			return nil, errors.New("bluetooth: the board's DFU service is missing its control point or packet")
		}
		diag.Printf("bluetooth", "dfu: control point 0x%04x, packet 0x%04x", d.control, d.packet)
		if err := att.Subscribe(*cp, func(b []byte) {
			diag.Printf("bluetooth", "dfu: control point says % X", b)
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
	return nil, fmt.Errorf("%w: it offers no legacy DFU service", ErrNoDFUService)
}

// lastWord writes to the control point and leaves the board to restart. The
// control point takes only a write request, and the link goes with the
// reset, so the request's own answer may never come: nothing waits for it.
func (d *DFU) lastWord(op []byte) {
	go func() {
		err := d.att.Write(d.control, op)
		diag.Printf("bluetooth", "dfu: % X before the restart answered %v", op, err)
	}()
}

// Send takes the bootloader through one part of an update, saying how far it
// is.
func (d *DFU) Send(p DFUPart, progress func(sent, total int)) error {
	if err := d.att.Write(d.control, []byte{dfuStart, p.Type}); err != nil {
		return fmt.Errorf("starting the update: %w", err)
	}
	if err := d.att.WriteCommand(d.packet, p.sizes()); err != nil {
		return err
	}
	if err := d.answer(dfuStart); err != nil {
		return err
	}
	if err := d.att.Write(d.control, []byte{dfuInit, 0}); err != nil {
		return err
	}
	if err := d.att.WriteCommand(d.packet, p.Init); err != nil {
		return err
	}
	if err := d.att.Write(d.control, []byte{dfuInit, 1}); err != nil {
		return err
	}
	if err := d.answer(dfuInit); err != nil {
		return err
	}
	if err := d.att.Write(d.control, []byte{dfuReceiptsReq, dfuEvery, 0}); err != nil {
		return err
	}
	if err := d.att.Write(d.control, []byte{dfuReceive}); err != nil {
		return err
	}
	if err := d.image(p.Image, progress); err != nil {
		return err
	}
	if err := d.answer(dfuReceive); err != nil {
		return err
	}
	if err := d.att.Write(d.control, []byte{dfuValidate}); err != nil {
		return err
	}
	if err := d.answer(dfuValidate); err != nil {
		return err
	}
	// The bootloader resets into what it now holds, and the link goes with it.
	d.lastWord([]byte{dfuActivate})
	return nil
}

// image sends the image, waiting for each receipt the bootloader owes.
func (d *DFU) image(img []byte, progress func(sent, total int)) error {
	n := 0
	for off := 0; off < len(img); off += dfuChunk {
		end := min(off+dfuChunk, len(img))
		if err := d.att.WriteCommand(d.packet, img[off:end]); err != nil {
			return fmt.Errorf("sending the image at byte %d: %w", off, err)
		}
		n++
		if n%dfuEvery == 0 && end < len(img) {
			if err := d.receipt(); err != nil {
				return err
			}
			progress(end, len(img))
		}
	}
	progress(len(img), len(img))
	return nil
}

func (d *DFU) receipt() error {
	select {
	case b := <-d.notes:
		if len(b) < 1 || b[0] != dfuReceipt {
			return fmt.Errorf("the bootloader answered % X where it owed a receipt", b)
		}
		return nil
	case <-time.After(dfuWait):
		return errors.New("the bootloader stopped confirming what it received")
	}
}

// answer waits for the response to op and says what went wrong in it.
func (d *DFU) answer(op byte) error {
	select {
	case b := <-d.notes:
		if len(b) < 3 || b[0] != dfuResponse || b[1] != op {
			return fmt.Errorf("the bootloader answered % X to opcode %d", b, op)
		}
		if b[2] != 1 {
			return fmt.Errorf("the bootloader refused step %d: %s", op, dfuStatus(b[2]))
		}
		return nil
	case <-time.After(dfuWait):
		return fmt.Errorf("the bootloader did not answer step %d", op)
	}
}

func dfuStatus(s byte) string {
	switch s {
	case 2:
		return "not in a state to take it"
	case 3:
		return "not supported"
	case 4:
		return "the image is larger than it has room for"
	case 5:
		return "the image's CRC does not match its init packet"
	case 6:
		return "the operation failed"
	}
	return fmt.Sprintf("status %d", s)
}

// secureInit says whether an init packet is Secure DFU's: a protobuf message
// whose one top-level field, the command or the signed command, runs exactly
// to its end. A manifest need not say which protocol its package is for, and
// the legacy init packet is a fixed structure that does not read that way.
func secureInit(b []byte) bool {
	if len(b) < 2 || (b[0] != 0x0A && b[0] != 0x12) {
		return false
	}
	n, used := binary.Uvarint(b[1:])
	return used > 0 && uint64(len(b)) == 1+uint64(used)+n
}
