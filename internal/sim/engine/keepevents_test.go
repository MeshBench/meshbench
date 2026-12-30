package engine

import (
	"fmt"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/capture"
)

// A long run lets its oldest events go and still counts every one.
func TestOldEventsGoAndTheTotalsStay(t *testing.T) {
	e := New(nil, Config{KeepEvents: 10_000})
	const sent = 30_000
	for i := range sent {
		id := uint64(i + 1)
		e.record(Event{AtMs: uint32(i), Kind: "rx", From: "A", To: fmt.Sprint("B", i%2), PacketID: id})
		e.Ledger.Record(capture.Reception{PacketID: id, FromNode: "A", ToNode: "B"})
		e.letGoOld()
	}
	if n := len(e.Events()); n < 10_000 || n > 12_500 {
		t.Errorf("%d events kept, want 10,000 to 12,500", n)
	}
	if n := e.EventCount(); n != sent {
		t.Errorf("counted %d events, want %d", n, sent)
	}
	tail, total := e.EventsTail(5)
	if len(tail) != 5 || total != sent || tail[4].AtMs != sent-1 {
		t.Errorf("the tail is %d of %d, ending at %d", len(tail), total, tail[len(tail)-1].AtMs)
	}
	if got := len(e.EventsSince(sent - 100)); got != 100 {
		t.Errorf("%d events in the last 100 ms, want 100", got)
	}
	if rows := len(e.Ledger.Rows()); rows >= sent || rows < 10_000 {
		t.Errorf("%d receptions kept", rows)
	}
	if len(e.Ledger.ForPacket(e.Events()[0].PacketID)) != 1 {
		t.Error("the oldest packet kept has lost who heard it")
	}
	// Received at the start, which the events no longer say.
	for _, r := range e.Check([]Assertion{{Kind: AssertReceives, Node: "B1", WithinMs: 5}, {Kind: AssertReceives, WithinMs: 5}}) {
		if !r.Passed {
			t.Errorf("a check on the start of the run now fails: %s", r.Detail)
		}
	}
}

func TestEveryEventIsKeptUnlessAsked(t *testing.T) {
	e := New(nil, Config{})
	for i := range 20_000 {
		e.record(Event{AtMs: uint32(i), Kind: "tx", From: "A", PacketID: uint64(i + 1)})
		e.letGoOld()
	}
	if n := len(e.Events()); n != 20_000 {
		t.Errorf("%d of 20,000 kept", n)
	}
}
