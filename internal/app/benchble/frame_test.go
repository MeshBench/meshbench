package benchble

import (
	"bytes"
	"testing"
)

// The node's output comes off the port in whatever pieces TCP hands over, and
// each notification must be one whole frame without the port's prefix.
func TestTheNodesOutputIsCutIntoOneFramePerNotification(t *testing.T) {
	var d deframer
	same := func(got [][]byte, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("got %q, want %q", got, want)
		}
		for i := range want {
			if !bytes.Equal(got[i], []byte(want[i])) {
				t.Fatalf("got %q, want %q", got, want)
			}
		}
	}
	same(d.feed([]byte(">\x03\x00abc")), "abc")
	same(d.feed([]byte(">")))
	same(d.feed([]byte("\x02\x00x")))
	same(d.feed([]byte("y>\x01\x00z")), "xy", "z")
	same(d.feed([]byte("noise>\x01\x00q")), "q")
	big := bytes.Repeat([]byte{7}, 300)
	same(d.feed(append([]byte{'>', byte(len(big)), byte(len(big) >> 8)}, big...)), string(big))
}

// A write from the app reaches the node framed as a client's would be.
func TestAnAppsWriteIsFramedForTheNode(t *testing.T) {
	if got := frameIn([]byte("hello")); !bytes.Equal(got, []byte("<\x05\x00hello")) {
		t.Fatalf("%q", got)
	}
}
