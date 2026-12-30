package session

import (
	"maps"
	"slices"
	"testing"
	"weak"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Two nodes were stopped while the network was still starting, a setting was
// changed, and all three came back.
func TestAChangeDuringAStartOwesOnlyTheNodesItIsFor(t *testing.T) {
	for _, c := range []struct {
		what    string
		stopped []string
		only    map[string]bool
		want    []string
		part    bool
	}{
		{what: "a start of every node", want: nil},
		{what: "two stopped since", stopped: []string{"b", "c"}, want: []string{"a"}, part: true},
		{what: "a start of one", only: map[string]bool{"b": true}, want: []string{"b"}, part: true},
	} {
		s := &Sim{gpuAsked: true}
		s.build([]scenario.Node{repeaterNode("a"), repeaterNode("b"), repeaterNode("c")}, 869.618)
		s.starting.Store(true)
		s.startedFor, s.startingOnly = weak.Make(s.eng), c.only
		for _, n := range c.stopped {
			s.eng.KeepDown(n, true)
		}
		s.noteFirmwareUp()
		if got := slices.Sorted(maps.Keys(s.wasUp)); !slices.Equal(got, c.want) || s.partUp != c.part || !s.comeBack {
			t.Errorf("%s: owes %v, part %v, coming back %v", c.what, got, s.partUp, s.comeBack)
		}
		s.starting.Store(false)
		s.Close()
	}
}
