package validate

import (
	"testing"
	"time"
)

var noon = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

func heard(id, who string, after time.Duration, relays ...string) Copy {
	return Copy{PacketID: id, Observer: who, Relays: relays, At: noon.Add(after)}
}

// between also has each listener report one packet twice, as most do.
func between(t *testing.T, copies []Copy, from, to string) Listened {
	t.Helper()
	copies = append(copies, heard("r", to, 0, "A"), heard("r", to, 0, "B"))
	for _, l := range Listening(copies) {
		if l.From == from && l.To == to {
			return l
		}
	}
	return Listened{From: from, To: to}
}

// A packet one observer heard from a relay is one another observer missed.
func TestAMissedPacketIsCounted(t *testing.T) {
	copies := []Copy{
		heard("1", "Near", 0, "Hill"), heard("1", "Far", 0, "Hill"),
		heard("2", "Near", time.Minute, "Hill"), heard("2", "Far", time.Minute, "Glen"),
	}
	if l := between(t, copies, "Hill", "Far"); l.Sent != 2 || l.Heard != 1 {
		t.Errorf("Far heard %d of %d from Hill, want 1 of 2", l.Heard, l.Sent)
	}
}

// Its own report cannot count: the packets it missed would leave no trace, and
// every such link would come out perfect.
func TestAnObserverIsNotItsOwnProof(t *testing.T) {
	alone := []Copy{heard("1", "Far", 0, "Hill"), heard("2", "Far", 0, "Hill")}
	if l := between(t, alone, "Hill", "Far"); l.Sent != 0 {
		t.Errorf("%d transmissions counted on the listener's own word", l.Sent)
	}
	through := []Copy{heard("1", "Far", 0, "Hill"), heard("1", "Next", 0, "Hill", "Far")}
	if l := between(t, through, "Hill", "Far"); l.Sent != 0 {
		t.Errorf("%d counted from a copy the listener itself passed on", l.Sent)
	}
}

// A relay further back on the path sent it too, though nobody reported that copy.
func TestAnEarlierRelayIsKnownToHaveSent(t *testing.T) {
	copies := []Copy{heard("1", "Near", 0, "Hill", "Glen"), heard("9", "Far", 0, "Elsewhere")}
	if l := between(t, copies, "Hill", "Far"); l.Sent != 1 || l.Heard != 0 {
		t.Errorf("Far heard %d of %d from Hill, want 0 of 1", l.Heard, l.Sent)
	}
}

func TestAnObserverThatWasOffMissedNothing(t *testing.T) {
	copies := []Copy{heard("1", "Near", 0, "Hill"), heard("1", "Near", 0, "Hill")}
	for i := range copies {
		copies[i].At = noon.Add(time.Hour)
	}
	if l := between(t, copies, "Hill", "Far"); l.Sent != 0 {
		t.Errorf("an observer silent for an hour was charged with %d packets", l.Sent)
	}
}

func TestAPathWithAnUnknownRelayIsLeftOut(t *testing.T) {
	copies := []Copy{heard("1", "Near", 0, "", "Glen"), heard("9", "Far", 0, "Elsewhere")}
	if l := between(t, copies, "Glen", "Far"); l.Sent != 0 {
		t.Errorf("%d counted from a path nobody could read", l.Sent)
	}
}

// An observer that only ever reports the first copy says nothing by not
// reporting a later one.
func TestAnObserverThatReportsOnlyFirstCopiesIsLeftOut(t *testing.T) {
	copies := []Copy{
		heard("1", "Near", 0, "Hill"), heard("1", "Far", 0, "Glen"),
		heard("2", "Near", 0, "Hill"), heard("2", "Far", 0, "Glen"),
	}
	for _, l := range Listening(copies) {
		if l.To == "Far" {
			t.Errorf("counted %+v", l)
		}
	}
}
