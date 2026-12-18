package benchble

import "bytes"

// Over USB and TCP the companion protocol is framed: '>' (node to client) or
// '<' (client to node), a two-byte little-endian length, then the frame. Over
// Bluetooth it is not: each notification and each write is exactly one frame,
// with no prefix, which is how MeshCore's own Bluetooth transport and every
// app reading it work. So the node's port cannot be passed straight through: a
// phone would read the '>' and the length as the start of the frame.

// deframer undoes the framing on the node's output. Bytes before a '>' are
// not a frame and are dropped.
type deframer struct{ buf []byte }

// feed takes what the port gave and returns each frame it completed.
func (d *deframer) feed(data []byte) [][]byte {
	d.buf = append(d.buf, data...)
	var out [][]byte
	for {
		i := bytes.IndexByte(d.buf, '>')
		if i < 0 {
			d.buf = d.buf[:0]
			return out
		}
		d.buf = d.buf[i:]
		if len(d.buf) < 3 {
			return out
		}
		n := int(d.buf[1]) | int(d.buf[2])<<8
		if len(d.buf) < 3+n {
			return out
		}
		out = append(out, append([]byte(nil), d.buf[3:3+n]...))
		d.buf = d.buf[3+n:]
	}
}

// frameIn frames what the app wrote for the node's port.
func frameIn(payload []byte) []byte {
	n := len(payload)
	return append([]byte{'<', byte(n), byte(n >> 8)}, payload...)
}
