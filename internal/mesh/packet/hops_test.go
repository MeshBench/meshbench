package packet

import (
	"bytes"
	"testing"
)

// A path of three-byte hashes is written with its size, so it reads back as
// the hops it was and the payload is untouched.
func TestWithHopsKeepsTheHashSize(t *testing.T) {
	// A flood text message with one three-byte hop: header, length byte
	// (size code 2, one hop), the hop, then the payload.
	frame := []byte{0x09, 0x81, 0xAA, 0xBB, 0xCC, 0x01, 0x02, 0x03}
	got, err := WithHops(frame, [][]byte{{0x13, 0x60, 0xF7}, {0xD4, 0x1E, 0xE2}})
	if err != nil {
		t.Fatal(err)
	}
	d := Dissect(got)
	if d.Truncated || d.PathHashSize != 3 || d.HopCount() != 2 {
		t.Fatalf("read back as %d hops of %d bytes (%s)", d.HopCount(), d.PathHashSize, d.Problem)
	}
	if !bytes.Equal(d.Payload, []byte{0x01, 0x02, 0x03}) || !bytes.Equal(d.Hop(1), []byte{0xD4, 0x1E, 0xE2}) {
		t.Errorf("payload %X, second hop %X", d.Payload, d.Hop(1))
	}
	if none, _ := WithHops(frame, nil); Dissect(none).PathHashSize != 3 || Dissect(none).HopCount() != 0 {
		t.Errorf("no hops lost the frame's own size: % X", none)
	}
	for _, bad := range [][][]byte{{{1, 2, 3, 4, 5}}, {{1, 2}, {1, 2, 3}}} {
		if _, err := WithHops(frame, bad); err == nil {
			t.Errorf("% X was accepted", bad)
		}
	}
}
