package session

import (
	"reflect"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A flood from Ana: R1 relays, R2 relays, R3 hears and stays quiet, R4 never
// hears a copy.
func TestJourneySaysWhoRelayedWhoStayedQuietAndWhoNeverHeard(t *testing.T) {
	pk := &state.Packet{ID: 7, Journey: []state.PacketHop{
		{AtMs: 0, By: "Ana", Heard: []string{"R1"}, MissedBy: []string{"R4"}},
		{AtMs: 400, By: "R1", Hops: 1, Heard: []string{"Ana", "R2", "R3"}},
		{AtMs: 900, By: "R2", Hops: 2, Heard: []string{"R1", "R3"}, MissedBy: []string{"R4"}},
		{AtMs: 950, By: "R1", Hops: 1, Heard: []string{"R2"}},
	}}
	pk.RelayedBy, pk.HeardNotRelayed, pk.NeverHeard = whoRelayed(pk.Journey)
	pk.NotReached = notReached(pk.Journey, []scenario.Node{{Name: "Ana"}, {Name: "R1"}, {Name: "R2"},
		{Name: "R3"}, {Name: "R4"}, {Name: "Bo"}, {Name: "Beacon", Kind: scenario.Emitter}})
	j := journeyOf(pk)
	if j["origin"] != "Ana" || j["transmissions"] != 4 {
		t.Fatalf("origin and count: %v", j)
	}
	for k, want := range map[string][]string{
		"relayed_by": {"R1", "R2"}, "heard_not_relayed": {"R3"}, "never_heard": {"R4"},
		"not_reached": {"Bo"},
	} {
		if got := j[k].([]string); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", k, got, want)
		}
	}
}
