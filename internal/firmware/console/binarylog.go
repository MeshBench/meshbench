package console

// A console of binary log records, read back as text.
//
// A firmware built on defmt sends each log line as a record - a 0xFF marker,
// the record rzCOBS-encoded, a zero byte - and its command line's answers as
// companion frames between them, '>' and a length. Shown as it arrived it is
// noise with words in it, and some of the words are broken by the encoding's
// own bytes.
//
// The record is only half readable without the firmware's symbols: defmt
// sends the index of its format string, which lives in the image's symbol
// table, not on the wire. What is on the wire is each string argument whole,
// and mesh-rs logs its readable lines as one string apiece, so those come out
// exactly; a line made of numbers alone has no text to show and is left out.
// Given the firmware's ELF (DefmtTable), each record reads whole.

import (
	"bytes"

	"github.com/MeshBench/meshbench/internal/mesh/proto"
)

const (
	// frameFromNode opens a companion frame from the node.
	frameFromNode = '>'
	// maxFrame is longer than any companion frame; a '>' followed by a longer
	// length is not one.
	maxFrame = 512
	// minText is the shortest run of text kept from a record: shorter runs are
	// the record's own binary fields that happen to be printable.
	minText = 4
)

// binaryLog turns the stream into text a line at a time.
type binaryLog struct {
	pending []byte
	// table is the firmware's format strings, where its build carries them;
	// nil reads each record for its text alone.
	table *DefmtTable
	// begun is whether the first record has been seen. What a board says
	// before it - its ROM and bootloader - is text, and goes through as text.
	begun bool
}

// feed takes what arrived and returns the text it completes. A record or a
// frame split across two writes waits for the rest.
func (l *binaryLog) feed(p []byte) string {
	l.pending = append(l.pending, p...)
	var out bytes.Buffer
	if !l.begun {
		l.textUntilMarker(&out)
	}
	for len(l.pending) > 0 {
		n := l.next(&out)
		if n == 0 {
			break
		}
		l.pending = l.pending[n:]
	}
	return out.String()
}

// next reads one record or frame off the front, returning how many bytes it
// took, or 0 when the rest has not arrived.
func (l *binaryLog) next(out *bytes.Buffer) int {
	b := l.pending
	if b[0] == frameFromNode && len(b) >= 3 {
		n := int(b[1]) | int(b[2])<<8
		if n > 0 && n <= maxFrame {
			if len(b) < 3+n {
				return 0
			}
			reply(out, b[3:3+n])
			return 3 + n
		}
	}
	end := bytes.IndexByte(b, 0)
	if end < 0 {
		return 0
	}
	// The marker is a record of its own, 0xFF ended by the zero after it.
	if rec := b[:end]; len(rec) > 0 && (len(rec) != 1 || rec[0] != 0xFF) {
		dec := rzcobs(rec)
		if line, ok := l.table.Line(dec); ok {
			out.WriteString(line)
			out.WriteByte('\n')
		} else {
			text(out, dec)
		}
	}
	return end + 1
}

// reply is a command line's answer, as the firmware wrote it. Anything else a
// node pushes on its own is for a companion app, and is not console text.
func reply(out *bytes.Buffer, payload []byte) {
	if payload[0] != byte(proto.RespCLIReply) {
		return
	}
	out.Write(bytes.TrimRight(payload[1:], "\r\n"))
	out.WriteByte('\n')
}

// text keeps each run of printable bytes long enough to be words, a line
// apiece, without the length byte a string argument is sent behind.
func text(out *bytes.Buffer, b []byte) {
	start := -1
	for i := 0; i <= len(b); i++ {
		printable := i < len(b) && b[i] >= 0x20 && b[i] < 0x7F
		if printable && start < 0 {
			start = i
		}
		if printable || start < 0 {
			continue
		}
		run := b[start:i]
		if int(run[0]) == len(run)-1 {
			run = run[1:]
		}
		if len(run) >= minText {
			out.Write(run)
			out.WriteByte('\n')
		}
		start = -1
	}
}

// rzcobs undoes defmt's rzCOBS encoding of one record (its zero terminator
// already removed). The encoder writes each group's code after the group, so
// the record is read from its end:
//
//	0xxxxxxx  seven bytes, from bit 0 up: a set bit is a zero, a clear one a byte
//	1nnnnnnn  n+7 bytes, then a zero
//	11111111  134 bytes
//
// A group the record ends before finishing is the start of the line, kept as
// far as it goes. Zeros the encoder padded the last group with come out on
// the end, where nothing reads them.
func rzcobs(enc []byte) []byte {
	out := make([]byte, 0, len(enc)+len(enc)/7)
	i := len(enc)
	take := func() bool {
		if i == 0 {
			return false
		}
		i--
		out = append(out, enc[i])
		return true
	}
	for i > 0 {
		i--
		code := enc[i]
		switch {
		case code == 0xFF:
			for k := 0; k < 134 && take(); k++ {
			}
		case code&0x80 != 0:
			out = append(out, 0)
			for k := 0; k < int(code&0x7F)+7 && take(); k++ {
			}
		default:
			for bit := 6; bit >= 0; bit-- {
				if code&(1<<bit) != 0 {
					out = append(out, 0)
				} else if !take() {
					break
				}
			}
		}
	}
	for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
		out[l], out[r] = out[r], out[l]
	}
	return out
}

// textUntilMarker passes on the plain text a board prints before its first
// record, and begins reading records at the first byte that is not text. Not
// the marker alone: a history cut short may no longer hold it.
func (l *binaryLog) textUntilMarker(out *bytes.Buffer) {
	i := 0
	for i < len(l.pending) && isText(l.pending[i]) {
		i++
	}
	out.Write(l.pending[:i])
	l.pending = l.pending[i:]
	if len(l.pending) > 0 {
		l.begun = true
	}
}

func isText(b byte) bool {
	return b >= 0x20 && b < 0x7F || b == '\r' || b == '\n' || b == '\t'
}
