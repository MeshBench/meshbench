package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/proto"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// The node says a coding rate as its denominator and the model counts from
// one, so taking the node's word stored 4/8 as 4/12.
func TestTakingUpTheNodesRadioKeepsItsMeaning(t *testing.T) {
	st := state.New(10)
	s := &Sim{gpuAsked: true}
	Register(st, s)
	s.nodes = []scenario.Node{{Name: "Ana", Kind: scenario.Companion}}
	s.comps = map[string]*compSession{"Ana": {node: "Ana", self: &proto.SelfInfo{
		FreqKHz: 869618, BWKHz: 62.5, SF: 8, CR: 8, TxPowerDBm: 22}}}
	go st.Run(t.Context())
	if _, err := st.Do(t.Context(), "node.radio_adopt", map[string]any{"node": "Ana"}); err != nil {
		t.Fatal(err)
	}
	if r := s.nodes[0].Radio; r.CodingRate != 4 || r.BandwidthHz != 62500 {
		t.Errorf("the model now has %+v", r)
	}
}
