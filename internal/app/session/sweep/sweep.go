// Package sweep offers one companion's mesh more and more messages, and counts
// how many of the receptions they could have made they did.
//
// Every cell is an experiment's: its own engine on its own seed, with the
// firmware each node is pinned to. An engine without firmware relays nothing,
// so its count is only ever the messages offered.
package sweep

import (
	"context"
	"math"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/session/experiment"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Plan is what to run.
type Plan struct {
	Arms  []Rate
	Seeds []uint64
	ForMs uint32
	Node  string
}

// Rate is one offered load.
type Rate struct {
	Name    string
	EveryMs uint32
}

// messages is how many it sends in a run: one at the start, then one each time
// it comes round before the run's sending ends.
func (r Rate) messages(forMs uint32) int {
	return int((forMs + r.EveryMs - 1) / r.EveryMs)
}

// DefaultPlan is small on purpose: a sweep somebody starts by accident should
// finish while they are still looking at it.
func DefaultPlan(node string) Plan {
	return Plan{
		Arms: []Rate{
			{Name: "every 4 s", EveryMs: 4000},
			{Name: "every 2 s", EveryMs: 2000},
			{Name: "every 1 s", EveryMs: 1000},
			{Name: "every 500 ms", EveryMs: 500},
		},
		Seeds: []uint64{1, 2, 3},
		ForMs: 30_000,
		Node:  node,
	}
}

// run executes the plan and returns the matrix, and the first reason a cell
// gave for not running. A cell not reached is NaN, which is drawn as absence: a
// sweep that was stopped must not look like one that measured nothing.
func run(ctx context.Context, s *session.Sim, p Plan, nodes []scenario.Node,
	progress func(done int)) (*state.Matrix, error) {
	n := len(p.Seeds)
	m := &state.Matrix{Metric: "delivered", Seeds: p.Seeds, Values: make([]float64, len(p.Arms)*n)}
	for i := range m.Values {
		m.Values[i] = math.NaN()
	}
	for _, a := range p.Arms {
		m.Arms = append(m.Arms, a.Name)
		m.Sent = append(m.Sent, a.messages(p.ForMs))
	}
	var failed error
	for i := range m.Values {
		got, err := experiment.Load(ctx, s, p.Node, p.Arms[i/n].EveryMs, p.ForMs, p.Seeds[i%n], nodes)
		if ctx.Err() != nil {
			return m, ctx.Err()
		}
		if err != nil {
			if failed == nil {
				failed = err
			}
		} else {
			m.Values[i] = float64(got)
		}
		progress(i + 1)
	}
	return m, failed
}
