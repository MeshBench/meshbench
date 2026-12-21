package console

import (
	"bytes"
	"strings"
	"testing"
)

// Every case of defmt 1.0's own encoder test, read back. The encoder pads its
// last group with zeros, which come out on the end; nothing reads past the
// record's fields, so they are trimmed before comparing.
func TestRzcobsReadsWhatDefmtsEncoderWrote(t *testing.T) {
	seq := func(from, to byte) []byte {
		var b []byte
		for v := from; ; v++ {
			b = append(b, v)
			if v == to {
				return b
			}
		}
	}
	cat := func(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
	cases := []struct{ dec, enc []byte }{
		{nil, []byte{}},
		{[]byte{0x00}, []byte{0x7f}},
		{[]byte{0x01}, []byte{0x01, 0x7e}},
		{[]byte{0x00, 0x01}, []byte{0x01, 0x7d}},
		{[]byte{0x01, 0x02}, []byte{0x01, 0x02, 0x7c}},
		{[]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x00}, []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x40}},
		{[]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77}, []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x80}},
		{[]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}, []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x81}},
		{cat(make([]byte, 13), []byte{0xff}), []byte{0x7f, 0xff, 0x3f}},
		{[]byte{0, 0, 0, 0, 0, 0x44, 0, 0, 0, 0, 0, 0, 0, 0xff}, []byte{0x44, 0x5f, 0xff, 0x3f}},
		{seq(0x01, 0x85), cat(seq(0x01, 0x85), []byte{0xfe})},
		{seq(0x01, 0x86), cat(seq(0x01, 0x86), []byte{0xff})},
		{cat(seq(0x01, 0x86), []byte{0x00}), cat(seq(0x01, 0x86), []byte{0xff, 0x7f})},
	}
	for _, c := range cases {
		got := bytes.TrimRight(rzcobs(c.enc), "\x00")
		want := bytes.TrimRight(c.dec, "\x00")
		if !bytes.Equal(got, want) {
			t.Errorf("rzcobs(% x) = % x, want % x", c.enc, got, want)
		}
	}
}

// A record as mesh-rs sends one: the marker, an encoded line with its string
// behind a length byte, the terminator. Then a command line's answer as a
// frame, and a frame the console has no business showing.
func TestABinaryConsoleReadsAsItsLines(t *testing.T) {
	line := "identity: [f4, a2, ce, 7a]"
	// index, a zero byte inside the timestamp, the length, the string
	payload := append([]byte{0x12, 0x00, 0x34, byte(len(line))}, line...)
	stream := append([]byte{0xFF, 0x00}, encode(payload)...)
	stream = append(stream, 0x00)
	stream = append(stream, '>', 9, 0, 29)
	stream = append(stream, "xx|  -> ok"[:8]...)
	stream = append(stream, '>', 2, 0, 0x80, 0x01)

	var l binaryLog
	got := l.feed(stream[:7]) + l.feed(stream[7:])
	want := line + "\nxx|  -> \n"
	if got != want {
		t.Fatalf("read %q, want %q", got, want)
	}
	if strings.Contains(got, "\x00") || len(l.pending) != 0 {
		t.Errorf("left %d bytes unread", len(l.pending))
	}
}

// A board's ROM and bootloader print text before the first record, and it
// reads as the text it is rather than as records cut into pieces.
func TestTextBeforeTheFirstRecordStaysText(t *testing.T) {
	boot := "I (44) boot: Loaded app from partition at offset 0x10000\r\n"
	line := "radio ready"
	payload := append([]byte{0x12, 0x00, byte(len(line))}, line...)
	stream := append([]byte(boot), 0xFF, 0x00)
	stream = append(stream, encode(payload)...)
	stream = append(stream, 0x00)

	var l binaryLog
	got := l.feed(stream[:20]) + l.feed(stream[20:])
	if want := boot + line + "\n"; got != want {
		t.Fatalf("read %q, want %q", got, want)
	}
}

// encode is defmt's rzCOBS encoder, written out for the test.
func encode(data []byte) []byte {
	var out []byte
	run, zeros := 0, byte(0)
	for _, v := range data {
		if run < 7 {
			if v == 0 {
				zeros |= 1 << run
			} else {
				out = append(out, v)
			}
			run++
			if run == 7 && zeros != 0 {
				out = append(out, zeros)
				run, zeros = 0, 0
			}
			continue
		}
		if v == 0 {
			out = append(out, byte(run-7)|0x80)
			run, zeros = 0, 0
			continue
		}
		out = append(out, v)
		if run++; run == 134 {
			out = append(out, 0xFF)
			run, zeros = 0, 0
		}
	}
	switch {
	case run >= 1 && run <= 6:
		out = append(out, (zeros|(0xFF<<run))&0x7F)
	case run >= 7:
		out = append(out, byte(run-7)|0x80)
	}
	return out
}
