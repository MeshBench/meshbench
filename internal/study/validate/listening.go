package validate

import (
	"slices"
	"sort"
	"strings"
	"time"
)

// Copy is one copy of a packet as an observer heard it. Relays are the nodes
// it had crossed, in order; one nobody could name is empty.
type Copy struct {
	PacketID string
	Observer string
	Relays   []string
	At       time.Time
}

// Listened is how much of what one node sent another heard. Sent counts only
// transmissions some other observer proves, while the listener was reporting.
type Listened struct {
	From, To    string
	Sent, Heard int
}

// awakeFor is how near in time an observer must have reported something to
// count as listening.
const awakeFor = 5 * time.Minute

// transmission is one packet leaving one relay: who heard that copy, and the
// reports that prove it was sent.
type transmission struct {
	at     time.Time
	path   []string
	heard  map[string]bool
	proofs []proof
}

type proof struct {
	observer string
	after    []string
}

// Listening works out, for every relay and every observer, how many of the
// relay's transmissions the observer could have heard and how many it did.
//
// A relay is known to have sent a packet when it is on the path of a copy
// somebody reported. A report from the listener itself, or one that came
// through it, proves nothing: the packets it missed would not be there.
func Listening(copies []Copy) []Listened {
	awake := map[string][]time.Time{}
	sent := map[string]*transmission{}
	for _, c := range copies {
		awake[c.Observer] = append(awake[c.Observer], c.At)
		if len(c.Relays) == 0 || slices.Contains(c.Relays, "") {
			continue
		}
		for k := 1; k <= len(c.Relays); k++ {
			key := c.PacketID + "\x00" + strings.Join(c.Relays[:k], "\x00")
			t := sent[key]
			if t == nil {
				t = &transmission{at: c.At, path: c.Relays[:k], heard: map[string]bool{}}
				sent[key] = t
			}
			if c.At.Before(t.at) {
				t.at = c.At
			}
			t.proofs = append(t.proofs, proof{c.Observer, c.Relays[k:]})
			if k == len(c.Relays) {
				t.heard[c.Observer] = true
			}
		}
	}
	for who := range awake {
		if !reportsRepeats(copies, who) {
			delete(awake, who)
		}
	}
	for _, at := range awake {
		slices.SortFunc(at, time.Time.Compare)
	}

	type pair struct{ from, to string }
	tally := map[pair]*Listened{}
	for _, t := range sent {
		for who, at := range awake {
			if slices.Contains(t.path, who) || !listening(at, t.at) || !t.provedWithout(who) {
				continue
			}
			p := pair{t.path[len(t.path)-1], who}
			l := tally[p]
			if l == nil {
				l = &Listened{From: p.from, To: p.to}
				tally[p] = l
			}
			l.Sent++
			if t.heard[who] {
				l.Heard++
			}
		}
	}
	out := make([]Listened, 0, len(tally))
	for _, l := range tally {
		out = append(out, *l)
	}
	slices.SortFunc(out, func(a, b Listened) int {
		return strings.Compare(a.From+"\x00"+a.To, b.From+"\x00"+b.To)
	})
	return out
}

// reportsRepeats is whether an observer reports a packet again when it hears
// another copy. One that never does would seem deaf to every later sender.
func reportsRepeats(copies []Copy, who string) bool {
	first := map[string]string{}
	for _, c := range copies {
		if c.Observer != who {
			continue
		}
		path := strings.Join(c.Relays, "\x00")
		if was, ok := first[c.PacketID]; ok && was != path {
			return true
		}
		first[c.PacketID] = path
	}
	return false
}

func (t *transmission) provedWithout(who string) bool {
	return slices.ContainsFunc(t.proofs, func(p proof) bool {
		return p.observer != who && !slices.Contains(p.after, who)
	})
}

// listening reports whether any of these sorted times is near this one.
func listening(reports []time.Time, at time.Time) bool {
	i := sort.Search(len(reports), func(i int) bool { return !reports[i].Before(at.Add(-awakeFor)) })
	return i < len(reports) && !reports[i].After(at.Add(awakeFor))
}
