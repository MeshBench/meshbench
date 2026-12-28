package companion

import (
	"bytes"
	"encoding/binary"
)

// maxFrame is longer than any frame a companion sends. A length above it is
// console text that happened to hold a '>'.
const maxFrame = 512

// Frame wraps a payload the way a companion device expects it.
//
// '<' towards the node, a little-endian length, then the payload. Sending the
// payload bare is not a malformed frame, it is console text: the firmware reads
// it as somebody typing and answers nothing, which is what an experiment
// measuring zero transmissions looked like, and what a fixture whose schedule
// aimed a message at a companion looked like after that.
//
// Here rather than beside one caller because two programs now put this envelope
// on a payload - the workbench when somebody types at a companion, and the
// headless fixture runner when a schedule says something. Serial deliberately
// does not frame anything, and still does not: this is what a caller wraps a
// payload in before handing it to the transport, not something the transport
// does on the way past.
func Frame(payload []byte) []byte {
	out := make([]byte, 0, 3+len(payload))
	out = append(out, '<')
	out = binary.LittleEndian.AppendUint16(out, uint16(len(payload)))
	return append(out, payload...)
}

// NextFrame takes the first whole frame out of a companion's output and gives
// back what follows it. Text outside a frame is dropped. With no whole frame
// yet, payload is nil and rest is what to keep until more arrives.
func NextFrame(buf []byte) (payload, rest []byte) {
	for {
		i := bytes.IndexByte(buf, '>')
		if i < 0 {
			return nil, nil
		}
		buf = buf[i:]
		if len(buf) < 3 {
			return nil, buf
		}
		n := int(binary.LittleEndian.Uint16(buf[1:3]))
		if n == 0 || n > maxFrame {
			buf = buf[1:]
			continue
		}
		if len(buf) < 3+n {
			return nil, buf
		}
		return buf[3 : 3+n], buf[3+n:]
	}
}
