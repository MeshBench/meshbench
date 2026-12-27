// Running the arms.
//
// Each cell is its own engine with its own node storage, because a node keeps
// its settings between runs exactly as hardware does: an arm that shares
// storage with the previous one loads the previous one's settings and never
// reaches the changed default. Both arms then return identical numbers and the
// change looks inert, which is the failure this whole apparatus exists to
// prevent.
package experiment

import (
	"context"
	"fmt"

	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/proto"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/provider"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func runExperiment(ctx context.Context, s *session.Sim, st *state.Store, e *experiment,
	nodes []scenario.Node) {

	// The store only ticks - and so only redraws the simulation - while it
	// believes something is playing. A sweep is the longest thing this
	// application does, and it used to run with the clock at zero and the map
	// still, which is indistinguishable from a hung one.
	_, _ = st.Do(ctx, "sim.play", nil)
	defer func() {
		e.mu.Lock()
		left := e.left
		e.mu.Unlock()
		done, release := session.Finishing(ctx)
		defer release()
		if left {
			// The cell in flight may have said how far it had got after the
			// network, and its progress line, were taken away.
			_, _ = st.Do(done, "job.done", "experiment")
		}
		e.mu.Lock()
		e.running = false
		// Last thing this goroutine does with the matrix: closed here so that
		// "the previous run has let go of the results" is a fact a start can
		// test rather than a guess it has to make.
		if e.done != nil {
			close(e.done)
		}
		e.mu.Unlock()
		// A stopped sweep must still pause the clock and say it finished, or
		// the map keeps running against an experiment that is over.
		if left {
			// The network it ran on has gone, and the clock and the panels
			// belong to the one that took its place.
			return
		}
		_, _ = st.Do(done, "sim.pause", nil)
		// Published once more now nothing is running: the verdict is only drawn
		// over a finished table, and the last cell was published before it was one.
		_, _ = st.Do(done, "experiment.results", nil)
		_, _ = st.Do(done, "experiment.finished", nil)
	}()

	done := 0
	for _, arm := range e.Arms {
		for _, seed := range e.Seeds {
			if ctx.Err() != nil {
				return
			}
			e.mu.Lock()
			e.status = fmt.Sprintf("%s, seed %d", arm.Label, seed)
			e.logf("running %s at seed %d", arm.Label, seed)
			e.mu.Unlock()

			r := runArm(ctx, s, e, arm, seed, nodes)
			e.mu.Lock()
			if !e.left {
				e.results = append(e.results, r)
			}
			e.mu.Unlock()

			if ctx.Err() != nil {
				return
			}
			done++
			_, _ = st.Do(ctx, "job.progress", state.Job{
				ID: "experiment", What: "running arms",
				Done: done, Total: e.runsTotal()})
			// Publish as it goes: an experiment that shows nothing until the
			// last cell is one nobody can tell is working.
			_, _ = st.Do(ctx, "experiment.results", nil)
		}
	}
}

// nodeNamed finds a node in the scenario by name.
func nodeNamed(nodes []scenario.Node, name string) scenario.Node {
	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}
	return scenario.Node{}
}

// companionSetup is what a sender has to be told before it can originate.
//
// Through the companion protocol, because that is the only interface a
// companion build has: the repeater CLI that configures everything else does
// not reach it. The clock first, since a message sent before it is set carries
// a timestamp from an epoch nobody else is in.
func companionSetup(n scenario.Node, arm session.ExpArm, e *experiment, at time.Time) [][]byte {
	r := n.Radio
	out := [][]byte{
		proto.SetDeviceTime(uint32(at.Unix())),
		proto.SetRadioParams(uint32(r.CentreHz/1000), uint32(r.BandwidthHz),
			uint8(r.SpreadFactor), uint8(r.CodingRate+4)),
		proto.SetTxPower(uint8(n.TxPowerDBm)),
	}
	if n.Name != "" {
		out = append(out, proto.SetAdvertName(n.Name))
	}
	// The scope every message this sender originates goes out under.
	//
	// Without it a sweep sends unscoped, which is not a cosmetic difference:
	// unscoped traffic is carried by a different set of repeaters, so the run
	// measures a different network from the one that was asked for. workbench1
	// set this per send and workbench2 inherited the loop without it.
	//
	// The name is canonicalised first because a region is spelled two ways and
	// both are right - the repeater CLI takes `region put sco` while the key on
	// the wire is derived from "#sco". Send under the bare name and every
	// repeater receives the packet, computes a different key, and declines to
	// forward it, with no error at either end.
	if s := session.CanonicalScope(e.Scope); s != "" {
		out = append(out, proto.SetDefaultScope(s, provider.RegionKey(s)))
	}
	// The arm's own path hash mode, which is a companion setting: what a
	// message carries is stamped by whoever originated it and honoured at
	// every hop, so this is the one that decides the experiment.
	if arm.PathHashMode != nil {
		out = append(out, proto.SetPathHashMode(uint8(*arm.PathHashMode)))
	}
	return out
}

// stage records where a cell has got to.
//
// Every line carries the arm and the seed, because the failure this is for is a
// cell that stops moving: without a stage the log says only which cell started,
// and a stall in attach looks exactly like a stall in the run loop.
func (e *experiment) stage(arm session.ExpArm, seed uint64, what string) {
	e.mu.Lock()
	e.logf("%s %d: %s", arm.Label, seed, what)
	e.mu.Unlock()
}

func registerExperimentDone(st *state.Store, s *session.Sim, e *experiment) {
	st.HandleInternal("experiment.finished", func(w *state.World, _ any) (any, error) {
		e.mu.Lock()
		n := len(e.results)
		warn := e.notAResultYet()
		e.mu.Unlock()
		w.Jobs = session.FinishJob(w.Jobs, "experiment")
		if warn != "" {
			w.Say(fmt.Sprintf("experiment finished, %d runs - %s", n, warn))
		} else {
			w.Say(fmt.Sprintf("experiment finished: %d runs", n))
		}
		return map[string]any{"runs": n, "warning": warn}, nil
	})
}

// settleFactor is how much simulated time stands in for a second of settling
// where the firmware keeps the run's clock: what a second of real stepping came
// to on the machine the settling times were chosen on.
const settleFactor = 4

// settle advances the engine until the firmware has read and answered what it
// was just told. On this computer's clock where a board is emulated, since that
// is the clock it boots on, and on the run's own otherwise.
func settle(ctx context.Context, eng *engine.Engine, wallClock bool, d time.Duration) error {
	deadline := time.Now().Add(d)
	until := eng.NowMs() + uint32(d.Milliseconds())*settleFactor
	for {
		if wallClock && !time.Now().Before(deadline) || !wallClock && eng.NowMs() >= until {
			return nil
		}
		if err := eng.Step(ctx); err != nil {
			return err
		}
		if wallClock {
			time.Sleep(2 * time.Millisecond)
		}
	}
}
