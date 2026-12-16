package engine

import "testing"

func TestNodeHeardKeepsTheReceiversLastFrames(t *testing.T) {
	e := &Engine{}
	for i := range heardKept + 3 {
		e.record(Event{AtMs: uint32(i), Kind: "rx", From: "A", To: "B", SNRdB: float64(i)})
	}
	e.record(Event{AtMs: 99, Kind: "tx", From: "B"})
	e.record(Event{AtMs: 100, Kind: "miss", From: "A", To: "B", SNRdB: -20})
	h := e.NodeHeard("B")
	if len(h) != heardKept || h[0].AtMs != 4 {
		t.Fatalf("kept %d frames from %d", len(h), h[0].AtMs)
	}
	if last := h[len(h)-1]; last.Decoded || last.SNRdB != -20 {
		t.Errorf("the miss read as %+v", last)
	}
	if len(e.NodeHeard("A")) != 0 {
		t.Error("a sender's own frames were counted as heard")
	}
}
