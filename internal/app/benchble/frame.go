package benchble

import (
	"bytes"

	"github.com/MeshBench/meshbench/internal/mesh/companion"
)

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
		payload, rest := companion.NextFrame(d.buf)
		if payload == nil {
			d.buf = rest
			return out
		}
		out = append(out, bytes.Clone(payload))
		d.buf = rest
	}
}

// frameIn frames what the app wrote for the node's port.
func frameIn(payload []byte) []byte {
	n := len(payload)
	return append([]byte{'<', byte(n), byte(n >> 8)}, payload...)
}
