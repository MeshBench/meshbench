package packet

import "fmt"

// WithHops returns the frame with its path replaced by these hops, keeping
// the hash size in the length byte.
//
// RewritePath writes a plain byte count, which reads back as one-byte hashes;
// a frame recorded on a network using three-byte hashes needs the size kept,
// or its path reads as three times as many hops. Every hop must be the same
// size, 1 to 4 bytes, and there can be at most 63 of them. With no hops the
// frame's own size is kept.
func WithHops(frame []byte, hops [][]byte) ([]byte, error) {
	d := Dissect(frame)
	if d.Truncated {
		return nil, fmt.Errorf("packet: cannot rewrite a truncated frame: %s", d.Problem)
	}
	size := d.PathHashSize
	if len(hops) > 0 {
		size = len(hops[0])
	}
	if size < 1 || size > 4 {
		return nil, fmt.Errorf("packet: a hop of %d bytes; MeshCore's are 1 to 4", size)
	}
	if len(hops) > 63 {
		return nil, fmt.Errorf("packet: %d hops do not fit the six-bit hop count", len(hops))
	}
	head := 1
	if d.HasTransport {
		head += 4
	}
	out := make([]byte, 0, head+1+len(hops)*size+len(d.Payload))
	out = append(out, frame[:head]...)
	out = append(out, byte(size-1)<<6|byte(len(hops)))
	for _, h := range hops {
		if len(h) != size {
			return nil, fmt.Errorf("packet: hops of %d and %d bytes in one path", size, len(h))
		}
		out = append(out, h...)
	}
	return append(out, d.Payload...), nil
}
