package firmware

import "testing"

// The network tail is found from the end of the record, and only where the
// record says it has one.
func TestTheNetworkTail(t *testing.T) {
	record := func(n int, caps byte) []byte {
		b := make([]byte, n)
		b[47] = caps
		copy(b[n-3:], []byte{0x24, 0xb4, 1})
		return b
	}
	for _, n := range []int{51, 60, powerTailAt + powerTailLen + 8 + 3} {
		if w, inv := decodeNetwork(record(n, capNetwork|capSignal)); w != 0x24b4 || !inv {
			t.Errorf("%d bytes: %#04x %v", n, w, inv)
		}
		if w, inv := decodeNetwork(record(n, capSignal)); w != 0 || inv {
			t.Errorf("%d bytes with no tail: %#04x %v", n, w, inv)
		}
	}
	if w, _ := decodeNetwork(record(50, capNetwork)); w != 0 {
		t.Errorf("a record too short for its tail gave %#04x", w)
	}
}
