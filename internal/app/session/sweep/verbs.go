// The sweep verbs: run an offered-load sweep over the selected node, and take
// its result back into the world.
package sweep

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"sync/atomic"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/session/experiment"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// running is the sweep in flight, so replacing the network can end it. cancel is
// touched only on the store's goroutine; left tells the worker its network has
// gone, and the clock now belongs to another.
type running struct {
	cancel context.CancelFunc
	left   *atomic.Bool
}

func sweepOf(s *session.Sim) *running {
	return session.DomainState(s, "sweep", func() *running { return &running{} })
}

// leaveNetwork ends a sweep of the network being replaced.
func leaveNetwork(s *session.Sim, w *state.World) {
	r := sweepOf(s)
	if r.cancel == nil {
		return
	}
	r.left.Store(true)
	r.cancel()
	r.cancel = nil
	s.BenchTake(nil)
	w.Jobs = session.FinishJob(w.Jobs, "sweep")
	w.Say("the load sweep was stopped: it belonged to the network being replaced")
}

func registerSweep(st *state.Store, s *session.Sim) {
	live := sweepOf(s)
	st.Handle("sweep.run", func(w *state.World, p any) (any, error) {
		if s.Engine() == nil || len(s.Nodes()) == 0 {
			return nil, fmt.Errorf("no network to sweep")
		}
		if live.cancel != nil {
			return nil, fmt.Errorf("a load sweep is already running")
		}
		if experiment.Running(s) {
			return nil, fmt.Errorf("an experiment is running, and it has the network until it finishes")
		}
		node, err := sweptNode(w, s, p)
		if err != nil {
			return nil, err
		}
		plan := DefaultPlan(node)
		total := len(plan.Arms) * len(plan.Seeds)
		nodes := append([]scenario.Node(nil), s.Nodes()...)
		ctx, cancel := context.WithCancel(context.Background())
		left := &atomic.Bool{}
		live.cancel, live.left = cancel, left
		w.Say(fmt.Sprintf("sweeping %d rates over %d seeds from %s", len(plan.Arms), len(plan.Seeds), node))
		// On a worker, with progress: these are short runs of the whole mesh and
		// the interface has to stay usable while they go.
		go sweepOn(ctx, cancel, left, st, s, plan, nodes)
		return map[string]any{"arms": len(plan.Arms), "seeds": len(plan.Seeds), "runs": total, "node": node}, nil
	})

	st.Handle("sweep.results", func(w *state.World, _ any) (any, error) {
		if w.Matrix == nil {
			return map[string]any{"arms": []any{}}, nil
		}
		return Answer(w.Matrix), nil
	})

	st.HandleInternal("sweep.set", func(w *state.World, p any) (any, error) {
		d, ok := p.(finished)
		if !ok {
			return nil, session.WrongCallback("sweep.set")
		}
		live.cancel = nil
		w.Matrix = d.m
		switch {
		case errors.Is(d.err, context.Canceled):
			w.Say("the load sweep was stopped")
		case d.err != nil:
			w.Say("some of the load sweep did not run: " + d.err.Error())
		default:
			w.Say(cmp.Or(saturation(d.m, d.m.Rows()), fmt.Sprintf("swept %d rates over %d seeds", len(d.m.Arms), len(d.m.Seeds))))
		}
		return nil, nil
	})
}

type finished struct {
	m   *state.Matrix
	err error
}

func sweepOn(ctx context.Context, cancel context.CancelFunc, left *atomic.Bool, st *state.Store, s *session.Sim,
	plan Plan, nodes []scenario.Node) {
	defer cancel()
	job := state.Job{ID: "sweep", What: "sweeping offered load",
		Total: len(plan.Arms) * len(plan.Seeds), Cancel: cancel}
	_, _ = st.Do(ctx, "job.progress", job)
	// The store only draws the run while something is playing.
	_, _ = st.Do(ctx, "sim.play", nil)
	m, err := run(ctx, s, plan, nodes, func(done int) {
		job.Done = done
		_, _ = st.Do(ctx, "job.progress", job)
	})
	end, release := session.Finishing(ctx)
	defer release()
	if left.Load() {
		_, _ = st.Do(end, "job.done", "sweep")
		return
	}
	_, _ = st.Do(end, "sim.pause", nil)
	_, _ = st.Do(end, "sweep.set", finished{m, err})
	_, _ = st.Do(end, "job.done", "sweep")
}

// sweptNode is the companion named, else the first one selected, else the
// network's first. Only a companion starts a message.
func sweptNode(w *state.World, s *session.Sim, p any) (string, error) {
	if name := session.PrimaryString(p, "node"); name != "" {
		n, found := session.FindNode(w.Nodes, name)
		if !found {
			return "", session.NoSuchNode(name)
		}
		if n.Kind != string(scenario.Companion) {
			return "", fmt.Errorf("%s is not a companion, and only a companion starts a message", name)
		}
		return name, nil
	}
	first := ""
	for _, n := range w.Nodes {
		if n.Kind != string(scenario.Companion) {
			continue
		}
		if n.Selected {
			return n.Name, nil
		}
		if first == "" {
			first = n.Name
		}
	}
	if first == "" {
		return "", fmt.Errorf("a load sweep needs a companion to send the messages, and this network has none")
	}
	return first, nil
}

// Answer is a matrix as a verb and the window give it. A cell that did not run
// is null: JSON has no NaN, and it must not read as one that measured nothing.
func Answer(m *state.Matrix) map[string]any {
	rows := m.Rows()
	arms := make([]map[string]any, len(rows))
	n := len(m.Seeds)
	for i, r := range rows {
		values := make([]any, n)
		for j, v := range m.Values[i*n : i*n+n] {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				values[j] = v
			}
		}
		arms[i] = map[string]any{"arm": r.Arm, "runs": r.Runs, "values": values}
		if r.Runs > 0 {
			arms[i]["mean"], arms[i]["low"], arms[i]["high"] = r.Mean, r.Low, r.High
		}
		if each, ok := reachOf(m, i, r); ok {
			arms[i]["sent"] = m.Sent[i]
			arms[i]["each"], arms[i]["each_low"], arms[i]["each_high"] = each.mean, each.low, each.high
		}
	}
	out := map[string]any{"metric": m.Metric, "seeds": m.Seeds, "arms": arms}
	if found := saturation(m, rows); found != "" {
		out["found"] = found
	}
	if m.BySeed != "" {
		out["by_seed"] = m.BySeed
	}
	return out
}

func init() {
	session.RegisterDomain(registerSweep)
	session.RegisterReplaced(leaveNetwork)
}
