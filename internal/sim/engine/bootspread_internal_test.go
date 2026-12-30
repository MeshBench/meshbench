package engine

import "testing"

// A node's place in the window is the seed's, stays inside it, and is nothing
// when there is no window.
func TestBootOffsetsFillTheirWindow(t *testing.T) {
	for _, spread := range []uint32{1_000, DefaultBootSpreadMs, 60_000} {
		var top uint32
		for i := range 500 {
			off := bootOffsetMs(7, i, spread)
			if off >= spread {
				t.Fatalf("node %d starts %d ms into a window of %d", i, off, spread)
			}
			if off != bootOffsetMs(7, i, spread) {
				t.Fatal("the same seed gave two starts")
			}
			top = max(top, off)
		}
		if top < spread*9/10 {
			t.Errorf("a window of %d ms was filled only to %d", spread, top)
		}
	}
	if off := bootOffsetMs(7, 3, 0); off != 0 {
		t.Errorf("no window still gave %d ms", off)
	}
}
