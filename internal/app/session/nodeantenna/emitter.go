package nodeantenna

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// registerEmitter is when an interference source is on: read with only a node
// named, and changed by naming either figure.
func registerEmitter(st *state.Store, s *session.Sim) {
	st.Handle("node.emitter", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, session.BadParams("node.emitter needs a node")
		}
		i, ok := s.NodeIndex(name)
		if !ok {
			return nil, session.NoSuchNode(name)
		}
		n := s.Nodes()[i]
		if n.Kind != scenario.Emitter {
			return nil, session.BadParams("%s is a %s, not an interference source", name, n.Kind)
		}
		was := onPct(n)
		on, err := session.NamedNumInRange("node.emitter", "on_pct", p, was, 0.1, 100)
		if err != nil {
			return nil, err
		}
		burst, err := session.NamedNumInRange("node.emitter", "burst_ms", p, n.BurstMs(), 1, scenario.MaxBurstMs)
		if err != nil {
			return nil, err
		}
		if on == was && burst == n.BurstMs() {
			return describeEmitter(n), nil
		}
		n.EmitterDutyPct, n.EmitterBurstMs = on, burst
		nodes := append([]scenario.Node(nil), s.Nodes()...)
		nodes[i] = n
		commit(st, s, w, nodes)
		if on == 100 {
			w.Say(name + " is always on")
		} else {
			w.Say(fmt.Sprintf("%s is on %g%% of the time, %g ms at a time", name, on, burst))
		}
		return describeEmitter(n), nil
	})
}

func describeEmitter(n scenario.Node) map[string]any {
	return map[string]any{"node": n.Name, "on_pct": onPct(n), "burst_ms": n.BurstMs()}
}

// onPct is how much of the time a source is on; never said is always.
func onPct(n scenario.Node) float64 {
	if n.EmitterDutyPct <= 0 {
		return 100
	}
	return n.EmitterDutyPct
}
