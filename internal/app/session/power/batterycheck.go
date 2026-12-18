package power

import (
	"fmt"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// batteryCheck is the battery pass condition: a node's charge, or with no
// node the lowest of every node whose power has been set, has to be at or
// above at_least percent and the node has to have power now. A check made
// at the end of a run says nothing about a night it was flat and recovered
// from; make it at the low point to catch that. Priced as
// node.power prices it, from the emulated hardware where that reported and
// from airtime where it did not, so the verdict and the battery on the bench
// agree.
func batteryCheck(s *session.Sim, wired map[string]*wiring, w *state.World, a state.Assertion) (bool, string, string) {
	want := fmt.Sprintf("at least %d%%, with power", a.AtLeast)
	names := []string{a.Node}
	if a.Node == "" {
		names = names[:0]
		for name, wr := range wired {
			if wr.set {
				names = append(names, name)
			}
		}
		sort.Strings(names)
	}
	if len(names) == 0 {
		return false, "no node has its power set", want
	}
	worst, worstName, flat := 2.0, "", false
	for _, name := range names {
		wr := wired[name]
		var found bool
		for _, n := range s.Nodes() {
			if n.Name != name || wr == nil || !wr.set {
				continue
			}
			found = true
			sp := s.Supply(name)
			l := ledgerFor(w, n, sp, wr)
			if d, _, ok := hardwareDraw(s, name, wr); ok {
				l.hardware(d, sp, wr, n, w.NowMs)
			}
			if l.SoC < worst {
				worst, worstName = l.SoC, name
			}
			flat = flat || l.Flat
		}
		if !found {
			return false, "no battery set on " + name, want
		}
	}
	got := fmt.Sprintf("%.1f%%", worst*100)
	if a.Node == "" {
		got += " (" + worstName + ", the lowest)"
	}
	if flat {
		got += ", flat now"
	}
	return !flat && worst*100 >= float64(a.AtLeast), got, want
}
