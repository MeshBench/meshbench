package engine

import "testing"

// Consecutive windows share their edge, so a frame started on it falls in both.
// It is told once: a chip told twice lands the frame twice.
func TestAFrameStartIsAnnouncedOnce(t *testing.T) {
	e := &Engine{inFlight: []transmission{
		{packetID: 1, startMs: 100, endMs: 400},
		{packetID: 2, startMs: 150, endMs: 450},
	}}
	ids := func(ts []transmission) []uint64 {
		var out []uint64
		for _, t := range ts {
			out = append(out, t.packetID)
		}
		return out
	}
	if got := ids(e.newStartsLocked(90, 100)); len(got) != 1 || got[0] != 1 {
		t.Fatalf("first window: %v, want [1]", got)
	}
	if got := ids(e.newStartsLocked(100, 150)); len(got) != 1 || got[0] != 2 {
		t.Fatalf("second window, sharing the edge at 100: %v, want only [2]", got)
	}
	// Once a frame has left the air it is forgotten.
	e.inFlight = e.inFlight[1:]
	e.newStartsLocked(150, 200)
	if e.announced[1] {
		t.Error("a frame no longer in flight is still remembered")
	}
}
