package usbip

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"
)

// host plays the kernel's side of USB/IP, as the protocol document lays it out.
type host struct {
	t   *testing.T
	c   net.Conn
	seq uint32
}

func (h *host) submit(dir, ep uint32, setup [8]byte, length int, out []byte) uint32 {
	h.seq++
	b := make([]byte, 48, 48+len(out))
	be := binary.BigEndian
	be.PutUint32(b[0:], cmdSubmit)
	be.PutUint32(b[4:], h.seq)
	be.PutUint32(b[8:], 1<<16|1)
	be.PutUint32(b[12:], dir)
	be.PutUint32(b[16:], ep)
	be.PutUint32(b[24:], uint32(length))
	copy(b[40:], setup[:])
	if _, err := h.c.Write(append(b, out...)); err != nil {
		h.t.Fatal(err)
	}
	return h.seq
}

// ret reads one RET_SUBMIT or RET_UNLINK: its seqnum, status and data.
func (h *host) ret(in bool) (uint32, int32, []byte) {
	_ = h.c.SetReadDeadline(time.Now().Add(2 * time.Second))
	var b [48]byte
	if _, err := io.ReadFull(h.c, b[:]); err != nil {
		h.t.Fatal(err)
	}
	be := binary.BigEndian
	n := int(be.Uint32(b[24:]))
	var data []byte
	if in && be.Uint32(b[0:]) == retSubmit && n > 0 {
		data = make([]byte, n)
		if _, err := io.ReadFull(h.c, data); err != nil {
			h.t.Fatal(err)
		}
	}
	return be.Uint32(b[4:]), int32(be.Uint32(b[20:])), data
}

func setup(reqType, req byte, value, length uint16) [8]byte {
	var s [8]byte
	s[0], s[1] = reqType, req
	binary.LittleEndian.PutUint16(s[2:], value)
	binary.LittleEndian.PutUint16(s[6:], length)
	return s
}

func TestAHostEnumeratesTheDeviceAndTalksToTheNode(t *testing.T) {
	srv, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Close() }()
	got := make(chan []byte, 4)
	lines := make(chan [2]bool, 4)
	d := &Device{VID: 0x1209, PID: 0x0001, Maker: "MeshBench", Product: "Companion A", Serial: "A",
		ToNode: func(b []byte) error { got <- b; return nil },
		Lines:  func(dtr, rts bool) { lines <- [2]bool{dtr, rts} }}
	id := srv.Add(d)

	// The device list, as `usbip list -r` asks for it.
	c, _ := net.Dial("tcp", srv.Addr())
	_, _ = c.Write([]byte{1, 0x11, 0x80, 0x05, 0, 0, 0, 0})
	list, _ := io.ReadAll(c)
	if len(list) != 12+312+8 || binary.BigEndian.Uint32(list[8:]) != 1 || cstring(list[12+256:12+288]) != id {
		t.Fatalf("devlist: %d bytes, %x", len(list), list[:12])
	}

	c, _ = net.Dial("tcp", srv.Addr())
	defer func() { _ = c.Close() }()
	req := []byte{1, 0x11, 0x80, 0x03, 0, 0, 0, 0}
	var bus [32]byte
	copy(bus[:], id)
	_, _ = c.Write(append(req, bus[:]...))
	rep := make([]byte, 8+312)
	if _, err := io.ReadFull(c, rep); err != nil || binary.BigEndian.Uint32(rep[4:]) != 0 {
		t.Fatalf("import refused: %v %x", err, rep[:8])
	}
	if !srv.Attached(id) {
		t.Error("the server does not count the device as attached")
	}
	h := &host{t: t, c: c}

	h.submit(dirIn, 0, setup(0x80, 6, 0x0100, 18), 18, nil)
	if _, st, dd := h.ret(true); st != 0 || len(dd) != 18 || dd[4] != 0x02 || binary.LittleEndian.Uint16(dd[8:]) != 0x1209 {
		t.Fatalf("device descriptor: %d %x", st, dd)
	}
	h.submit(dirIn, 0, setup(0x80, 6, 0x0200, 255), 255, nil)
	if _, _, cd := h.ret(true); len(cd) != 67 {
		t.Fatalf("configuration descriptor is %d bytes, want 67", len(cd))
	}
	h.submit(dirIn, 0, setup(0x80, 6, 0x0302, 255), 255, nil)
	if _, _, sd := h.ret(true); !bytes.Equal(sd, stringDescriptor("Companion A")) {
		t.Errorf("product string: %x", sd)
	}
	h.submit(dirIn, 0, setup(0x80, 6, 0x0F00, 5), 5, nil) // a BOS descriptor: not had
	if _, st, _ := h.ret(true); st != errPipe {
		t.Errorf("an unknown descriptor answered %d, want a stall", st)
	}
	h.submit(dirOut, 0, setup(0x21, 0x22, 3, 0), 0, nil)
	h.ret(false)
	if l := <-lines; l != [2]bool{true, true} {
		t.Errorf("control lines %v, want DTR and RTS", l)
	}

	// The notification endpoint waits for ever, until the host unlinks it.
	note := h.submit(dirIn, 1, [8]byte{}, 8, nil)
	in := h.submit(dirIn, 2, [8]byte{}, 64, nil)
	h.submit(dirOut, 2, [8]byte{}, 5, []byte("hello"))
	if _, st, _ := h.ret(false); st != 0 {
		t.Fatalf("bulk out: %d", st)
	}
	if b := <-got; string(b) != "hello" {
		t.Errorf("the node was sent %q", b)
	}
	_, _ = d.Write([]byte("hi back"))
	if seq, _, b := h.ret(true); seq != in || string(b) != "hi back" {
		t.Errorf("bulk in %d: %q", seq, b)
	}

	h.seq++
	u := make([]byte, 48)
	binary.BigEndian.PutUint32(u[0:], cmdUnlink)
	binary.BigEndian.PutUint32(u[4:], h.seq)
	binary.BigEndian.PutUint32(u[20:], note)
	_, _ = c.Write(u)
	if seq, st, _ := h.ret(false); seq != h.seq || st != errConnReset {
		t.Errorf("unlink: seq %d status %d", seq, st)
	}

	// Taken by one host, refused to a second.
	c2, _ := net.Dial("tcp", srv.Addr())
	defer func() { _ = c2.Close() }()
	_, _ = c2.Write(append(req, bus[:]...))
	rep2 := make([]byte, 8)
	_, _ = io.ReadFull(c2, rep2)
	if binary.BigEndian.Uint32(rep2[4:]) == 0 {
		t.Error("a second host imported a device already attached")
	}
}
