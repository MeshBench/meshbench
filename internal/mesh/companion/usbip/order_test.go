package usbip

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"testing"
)

// A host that keeps many reads open gets the node's output in order: each
// read answered in the order it was asked, holding the bytes that came next.
// cdc-acm keeps sixteen open, and a flasher's replies came back scrambled.
func TestManyOpenReadsGetTheStreamInOrder(t *testing.T) {
	srv, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	d := &Device{VID: 0x1209, PID: 0x0001, Serial: "O", ToNode: func([]byte) error { return nil }}
	id := srv.Add(d)
	c, err := net.Dial("tcp", srv.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var bus [32]byte
	copy(bus[:], id)
	_, _ = c.Write(append([]byte{1, 0x11, 0x80, 0x03, 0, 0, 0, 0}, bus[:]...))
	rep := make([]byte, 8+312)
	if _, err := io.ReadFull(c, rep); err != nil || binary.BigEndian.Uint32(rep[4:]) != 0 {
		t.Fatalf("import refused: %v", err)
	}
	h := &host{t: t, c: c}
	for range 16 {
		h.submit(dirIn, 2, [8]byte{}, 8, nil)
	}

	want := make([]byte, 6000)
	for i := range want {
		want[i] = byte(i * 7)
	}
	go func() {
		for i := 0; i < len(want); i += 3 {
			_, _ = d.Write(want[i : i+3])
		}
	}()
	var got []byte
	var last uint32
	for len(got) < len(want) {
		seq, st, data := h.ret(true)
		if st != 0 || seq <= last {
			t.Fatalf("read %d answered after %d, status %d", seq, last, st)
		}
		last = seq
		got = append(got, data...)
		h.submit(dirIn, 2, [8]byte{}, 8, nil)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("the stream arrived out of order")
	}
}
