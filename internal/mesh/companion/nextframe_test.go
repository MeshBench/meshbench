package companion

import (
	"bytes"
	"testing"
)

// A '>' in console text was read as a frame's start, and the length after it
// had the reader wait for thousands of bytes while every real frame was lost.
func TestTextWithAnArrowDoesNotHoldUpTheFramesAfterIt(t *testing.T) {
	buf := []byte("[RNG] self test -> FAIL\r\n>")
	buf = append(buf, '\r', '\n', '>', 0, 0)
	buf = append(buf, '>', 2, 0, 5, '>', 'x', '>', 1, 0, 9, '>', 4)

	var got [][]byte
	for {
		p, rest := NextFrame(buf)
		buf = rest
		if p == nil {
			break
		}
		got = append(got, bytes.Clone(p))
	}
	if len(got) != 2 || !bytes.Equal(got[0], []byte{5, '>'}) || !bytes.Equal(got[1], []byte{9}) {
		t.Fatalf("frames = %v, want [5 '>'] and [9]", got)
	}
	if !bytes.Equal(buf, []byte{'>', 4}) {
		t.Fatalf("kept %v, want the start of the frame still arriving", buf)
	}
}
