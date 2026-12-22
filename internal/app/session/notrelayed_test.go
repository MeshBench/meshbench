package session

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/packet"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// "Heard, did not relay" was a list of names and nothing more. Each now says
// what is known, and no more than is known.
func TestANodeThatStayedQuietSaysWhatRuledItOut(t *testing.T) {
	nodes := []scenario.Node{
		{Name: "Bo", Kind: scenario.Companion},
		{Name: "In", Kind: scenario.SimpleRepeater, Regions: []string{"sco"}},
		{Name: "Out", Kind: scenario.SimpleRepeater, Regions: []string{"ioi"}},
		{Name: "None", Kind: scenario.SimpleRepeater},
		{Name: "Any", Kind: scenario.SimpleRepeater, AllowAnyFlood: true},
	}
	pk := &state.Packet{HeardNotRelayed: []string{"Any", "Bo", "In", "None", "Out"},
		Scope:   state.PacketScope{Scoped: true, Name: "sco"},
		Journey: []state.PacketHop{{AtMs: 1000, By: "Ana", Heard: []string{"Any", "Bo", "In", "None", "Out"}}}}
	why := notRelayedWhy(pk, packet.Dissection{RouteType: 0}, nodes, 60_000)
	for name, want := range map[string]string{
		"Bo": "a companion", "Out": "sent to region sco, and it is only in ioi",
		"None": "it is in no region", "In": noReasonGiven, "Any": "it is in no region",
	} {
		if !strings.Contains(why[name], want) {
			t.Errorf("%s: %q, want %q", name, why[name], want)
		}
	}
	pk.Scope.Name = ""
	if w := notRelayedWhy(pk, packet.Dissection{}, nodes, 60_000)["In"]; !strings.Contains(w, "no node here is in") {
		t.Errorf("a region nobody holds: %q", w)
	}
	pk.Scope = state.PacketScope{}
	// A repeater draws a delay before it passes anything on.
	if w := notRelayedWhy(pk, packet.Dissection{}, nodes, 3000)["In"]; !strings.Contains(w, "may still") {
		t.Errorf("two seconds after hearing it: %q", w)
	}
	if w := notRelayedWhy(pk, packet.Dissection{RouteType: 2}, nodes, 60_000)["In"]; !strings.Contains(w, "set route") {
		t.Errorf("a direct message: %q", w)
	}
}
