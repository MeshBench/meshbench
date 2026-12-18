package engine

import "testing"

func TestNodeEventCountsSplitsBySenderAndReceiver(t *testing.T) {
	var e Engine
	e.record(Event{Kind: "tx", From: "A"})
	e.record(Event{Kind: "rx", From: "A", To: "B", SNRdB: 4.5})
	e.record(Event{Kind: "miss", From: "A", To: "B", Class: ClassCollision})
	a, _, heard := e.NodeEventCounts("A")
	b, snr, ok := e.NodeEventCounts("B")
	if a[ClassSent] != 1 || heard || b[ClassReceived] != 1 || b[ClassCollision] != 1 || !ok || snr != 4.5 {
		t.Fatalf("A %v, B %v snr %v %v", a, b, snr, ok)
	}
}
