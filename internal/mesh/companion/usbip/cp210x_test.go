package usbip

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"testing"
)

// A CP210x enumerates as the bridge, answers the part number the driver
// probes for, passes DTR and RTS on as they are masked in, and carries data
// on endpoint 1.
func TestACP210xIsTheBridgeAHostExpects(t *testing.T) {
	srv, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Close() }()
	got := make(chan []byte, 2)
	lines := make(chan [2]bool, 4)
	d := &Device{VID: 0x10C4, PID: 0xEA60, Chip: CP210x, Serial: "V3",
		ToNode: func(b []byte) error { got <- b; return nil },
		Lines:  func(dtr, rts bool) { lines <- [2]bool{dtr, rts} }}
	id := srv.Add(d)
	c, _ := net.Dial("tcp", srv.Addr())
	defer func() { _ = c.Close() }()
	var bus [32]byte
	copy(bus[:], id)
	_, _ = c.Write(append([]byte{1, 0x11, 0x80, 0x03, 0, 0, 0, 0}, bus[:]...))
	rep := make([]byte, 8+312)
	if _, err := io.ReadFull(c, rep); err != nil || rep[8+306] != 0 || rep[8+311] != 1 {
		t.Fatalf("import: %v, class %x, interfaces %d", err, rep[8+306], rep[8+311])
	}
	h := &host{t: t, c: c}

	h.submit(dirIn, 0, setup(0x80, 6, 0x0100, 18), 18, nil)
	if _, _, dd := h.ret(true); binary.LittleEndian.Uint16(dd[8:]) != 0x10C4 || dd[4] != 0 {
		t.Fatalf("device descriptor %x", dd)
	}
	h.submit(dirIn, 0, setup(0x80, 6, 0x0200, 255), 255, nil)
	if _, _, cd := h.ret(true); len(cd) != 32 || cd[9+5] != 0xFF {
		t.Fatalf("configuration %x", cd)
	}
	h.submit(dirIn, 0, setup(0xC0, cpVendor, cpGetPartnum, 1), 1, nil)
	if _, _, pn := h.ret(true); !bytes.Equal(pn, []byte{cpPartCP2102}) {
		t.Fatalf("part number %x", pn)
	}
	h.submit(dirOut, 0, setup(0x41, cpSetMHS, 0x0101, 0), 0, nil) // DTR up
	h.ret(false)
	h.submit(dirOut, 0, setup(0x41, cpSetMHS, 0x0202, 0), 0, nil) // RTS up, DTR kept
	h.ret(false)
	if a, b := <-lines, <-lines; a != [2]bool{true, false} || b != [2]bool{true, true} {
		t.Fatalf("lines %v then %v", a, b)
	}

	h.submit(dirOut, 1, [8]byte{}, 3, []byte("hey"))
	h.ret(false)
	if b := <-got; string(b) != "hey" {
		t.Fatalf("to the node: %q", b)
	}
	h.submit(dirIn, 1, [8]byte{}, 64, nil)
	_, _ = d.Write([]byte("ho"))
	if _, _, b := h.ret(true); string(b) != "ho" {
		t.Fatalf("from the node: %q", b)
	}
}

// Windows' own driver refuses to start a bridge that cannot go as fast as it
// is about to ask, and says nothing but "failed to start".
func TestACP210xSaysHowFastItGoes(t *testing.T) {
	d := &Device{Chip: CP210x}
	got, ok := d.cp210xControl(0xC1, cpGetProps, 0, 164, nil)
	if !ok || len(got) != int(binary.LittleEndian.Uint16(got)) {
		t.Fatalf("properties %x say they are %d long", got, binary.LittleEndian.Uint16(got))
	}
	if most := binary.LittleEndian.Uint32(got[20:]); most < 921600 {
		t.Errorf("fastest speed %d", most)
	}
}

func TestACP210xReadsBackWhatItWasTold(t *testing.T) {
	d := &Device{Chip: CP210x}
	d.cp210xControl(0x41, cpSetBaudrate, 0, 4, []byte{0, 0xC2, 1, 0})
	d.cp210xControl(0x41, cpSetLineCtl, 0x0800, 0, nil)
	if got, _ := d.cp210xControl(0xC1, cpGetBaudrate, 0, 4, nil); !bytes.Equal(got, []byte{0, 0xC2, 1, 0}) {
		t.Errorf("speed %x", got)
	}
	if got, _ := d.cp210xControl(0xC1, cpGetLineCtl, 0, 2, nil); !bytes.Equal(got, []byte{0, 8}) {
		t.Errorf("line control %x", got)
	}
}
