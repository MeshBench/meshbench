package engine

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A noisy place hears less and is heard as well as ever, in both modes.
func TestANoisySiteWorksOneWay(t *testing.T) {
	for _, mode := range []RFMode{RFCalculated, RFWaveform} {
		e := threeOnOneChannel(mode)
		margin := 0.0
		for _, m := range e.LinkMargins() {
			if m.From == 0 && m.To == 1 {
				margin = m.MarginDB
			}
		}
		e.nodes[1].changeSpec(func(s *scenario.Node) { s.SiteNoiseDB = margin + 10 })
		heard := func(from, to int) bool {
			e.InjectFrame(from, []byte{byte(from), 2, 3, 4, 5, 6, 7, 8, 9, 10})
			_ = e.Run(context.Background(), e.NowMs()+2000)
			for _, ev := range e.Events() {
				if ev.Kind == "rx" && ev.From == e.nodes[from].specRef().Name && ev.To == e.nodes[to].specRef().Name {
					return true
				}
			}
			return false
		}
		if heard(0, 1) {
			t.Errorf("mode %v: the noisy node heard the quiet one", mode)
		}
		if !heard(1, 0) {
			t.Errorf("mode %v: the quiet node did not hear the noisy one", mode)
		}
	}
}
