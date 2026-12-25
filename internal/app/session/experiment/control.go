// Starting, stopping and reporting on a run.
//
// Apart from the matrix verbs because the three of them share one hard fact
// that the definition verbs do not: the run happens on a goroutine that reports
// back through this same store, so nothing here may wait on it. A stop that
// blocked until the worker had gone would deadlock the worker, and a start that
// went ahead while the worker was still there would take the results table out
// from under it. Both are answered by asking the run whether it has finished,
// and refusing rather than waiting.
package experiment

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// leftSeconds is how long the cells still to run will take at the pace of the
// ones that have. There is no answer until one has finished: how fast a machine
// runs this mesh is not something to guess at.
func (e *experiment) leftSeconds(now time.Time) (int, bool) {
	done, total := len(e.results), e.runsTotal()
	if !e.running || done == 0 || e.began.IsZero() {
		return 0, false
	}
	each := now.Sub(e.began) / time.Duration(done)
	return int((each * time.Duration(max(0, total-done))).Seconds() + 0.5), true
}

// leaveNetwork ends what was running on the network just replaced, and forgets
// the results and senders that were only true of it. An experiment left going
// kept drawing the last network's nodes, and its clock, over the new one.
func leaveNetwork(s *session.Sim, w *state.World) {
	e := matrixOf(s)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.running {
		e.cancel()
		e.running, e.left = false, true
		s.BenchTake(nil)
		w.Jobs = session.FinishJob(w.Jobs, "experiment")
		w.Say("the experiment was stopped: it belonged to the network being replaced")
	}
	here := map[string]bool{}
	for _, n := range s.Nodes() {
		here[n.Name] = true
	}
	e.Senders = slices.DeleteFunc(slices.Clone(e.Senders), func(n string) bool { return !here[n] })
	e.results = nil
	w.ExperimentSenders = slices.Clone(e.Senders)
	e.clearShown(w)
}

func registerExperimentControl(st *state.Store, s *session.Sim, e *experiment) {
	st.Handle("experiment.state", func(w *state.World, _ any) (any, error) {
		e.mu.Lock()
		defer e.mu.Unlock()
		out := e.describe()
		out["running"] = e.running
		out["done"] = len(e.results)
		out["status"] = e.status
		// While it can still be changed, and not only once an hour is spent.
		out["not_reproducible_why"] = scenario.NotReproducible(s.Nodes())
		if left, ok := e.leftSeconds(time.Now()); ok {
			out["left_s"] = left
		}
		if n := len(e.log); n > 0 {
			out["log"] = e.log[max(0, n-12):]
		}
		return out, nil
	})

	st.Handle("experiment.start", func(w *state.World, _ any) (any, error) {
		e.mu.Lock()
		if e.running {
			e.mu.Unlock()
			return nil, fmt.Errorf("an experiment is already running")
		}
		if slices.ContainsFunc(w.Jobs, func(j state.Job) bool { return j.ID == "sweep" && !j.Finished }) {
			e.mu.Unlock()
			return nil, fmt.Errorf("a load sweep is running, and it has the network until it finishes")
		}
		if len(s.Nodes()) == 0 {
			e.mu.Unlock()
			return nil, fmt.Errorf("no network loaded")
		}
		if len(e.Senders) == 0 {
			e.mu.Unlock()
			return nil, fmt.Errorf("experiment.start needs at least one sender")
		}
		// Checked here rather than where either is set, because they can be
		// set in either order: a run that stops before the burst is fired
		// sends nothing, and every cell would come back an empty zero.
		if e.SendAtMs >= e.RunForMs {
			e.mu.Unlock()
			return nil, fmt.Errorf("each run stops at %d s but the message is sent at %d s, so nothing would be sent: run for longer, or send sooner",
				e.RunForMs/1000, e.SendAtMs/1000)
		}
		// Before the run, not in a log afterwards: a cell whose settings did
		// not apply compares two configurations that were the same.
		if why := s.RefuseUnprovisionable(e.Arms, s.Nodes()); why != "" {
			e.mu.Unlock()
			return nil, fmt.Errorf("refused: %s", why)
		}
		// Refused rather than started alongside the last run's tail. Waiting
		// here is not open to us, and starting anyway is what raced stale cells
		// into a new run's table.
		if e.done != nil {
			select {
			case <-e.done:
			default:
				e.mu.Unlock()
				return nil, fmt.Errorf(
					"the last experiment is still stopping - its current cell has " +
						"to finish before a new run can have the results table")
			}
		}
		e.running, e.results, e.status, e.began = true, nil, "starting", time.Now()
		e.done, e.left = make(chan struct{}), false
		e.clearShown(w)
		ctx, cancel := context.WithCancel(context.Background())
		e.cancel = cancel
		nodes := append([]scenario.Node(nil), s.Nodes()...)
		// Said here, at the start, and not only over the finished table. This
		// is the moment somebody commits an hour of machine time to a
		// comparison, and it is the last one at which knowing the arms will not
		// be comparable can save any of it.
		e.notReproducible = scenario.NotReproducible(nodes)
		e.waveform = s.RFModeName() == "waveform"
		why := e.notReproducible
		if why != "" {
			e.logf("not a comparison: %s", why)
		}
		e.mu.Unlock()

		if why != "" {
			w.Say("sweep started, but the arms will not be comparable: " + why)
		}
		// The same argument as the sentence above it, one step earlier: this
		// is the moment somebody commits machine time, and a spread the seeds
		// cannot produce is worth knowing before the hour is spent rather than
		// over the table afterwards. Only where there is more than one seed,
		// since one seed is already reported as one draw.
		if len(e.Seeds) > 1 && s.RFModeName() != "waveform" {
			w.Say("sweep started in calculated mode: the seeds will not separate " +
				"the arms, because nothing on that path is drawn per packet. " +
				"Senders, or waveform mode, are what give a spread here")
		}
		w.StartJob(state.Job{
			ID: "experiment", What: "running arms", Total: e.runsTotal()})
		go runExperiment(ctx, s, st, e, nodes)
		// Both keys always, as sim.state answers them: a script that has to
		// test for a key's presence before it can read the answer is a script
		// that will one day skip the test.
		return map[string]any{"running": true, "runs": e.runsTotal(),
			"reproducible": why == "", "not_reproducible_why": why}, nil
	})

	st.Handle("experiment.stop", func(w *state.World, _ any) (any, error) {
		e.mu.Lock()
		was := e.running
		if e.cancel != nil {
			e.cancel()
		}
		e.running = false
		done := len(e.results)
		// Whether the worker has actually left, which is not the same question
		// as whether it has been asked to.
		settled := e.done == nil
		if e.done != nil {
			select {
			case <-e.done:
				settled = true
			default:
			}
		}
		e.mu.Unlock()
		w.Jobs = session.FinishJob(w.Jobs, "experiment")
		if was && !settled {
			w.Say("experiment stopping - the cell in flight finishes first")
		} else {
			w.Say("experiment stopped")
		}
		return map[string]any{"stopped": was, "done": done,
			"total": e.runsTotal(), "settled": settled}, nil
	})
}
