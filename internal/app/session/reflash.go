package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// How long a build change waits for a start of the whole mesh to finish
// before starting its own node: three minutes, which a large emulated mesh
// can take.
const (
	reflashWaitStep  = 250 * time.Millisecond
	reflashWaitSteps = 720
)

// Reflash stops a node, gives it a different build, and starts it again.
//
// The whole cycle, because firmware is chosen when a node launches: setting the
// version on a running node changes nothing until something else restarts it,
// and a control that appears to do nothing is one somebody presses twice.
//
// The build is recorded before it returns, and only the restart runs behind
// it. Recorded in the background, a node that had just been placed had no
// version for as long as its old build took to stop, and a run started in
// that moment was refused with "no version pinned": the Breadboard's T-Deck
// template pins and plays in one breath, and lost that race now and then.
func (s *Sim) Reflash(ctx context.Context, st *state.Store, name string, b Build, seed uint64) error {
	if err := s.setFirmware(name, b); err != nil {
		return err
	}
	// The engine this change is for, taken here on the store's goroutine.
	eng := s.eng
	go func() {
		announce := func(what string) {
			s.setState(name, what)
			_, _ = st.Do(ctx, "nodes.stats", nil)
		}
		announce("stopping")
		if err := stopNodeOn(eng, name); err != nil {
			// Not running is not a failure here: the point is to end up
			// running the requested build.
			_ = err
		}
		announce("starting")
		if err := s.bringUpOn(ctx, eng, name, seed); err != nil {
			s.setState(name, "")
			// Not down on purpose: it was meant to come back up, so the next
			// Play or Start brings it, rather than treating it as switched off.
			if eng != nil {
				eng.KeepDown(name, false)
			}
			// The network was changed under it, which is somebody still building
			// their bench. The build is chosen, and the next start uses it.
			if errors.Is(err, engine.ErrClosedDuringAttach) {
				_, _ = st.Do(ctx, "node.reflashed", map[string]any{
					"node": name, "message": fmt.Sprintf("%s runs %s when it next starts", name, b.Describe())})
				return
			}
			_, _ = st.Do(ctx, "node.reflash_failed", map[string]any{
				"node": name, "reason": fmt.Sprintf("%s did not start on %s: %v", name, b.Describe(), err)})
			return
		}
		s.setState(name, "")
		// The name as a field, not recovered from the sentence. It used to be
		// the first word of this message, which is the node's name only for a
		// node whose name has no space in it - so "GM0KVE KINROSS Repeater"
		// refreshed a node called "GM0KVE", which is nothing, and the node
		// list kept the build it had before.
		_, _ = st.Do(ctx, "node.reflashed", map[string]any{
			"node": name, "message": name + " now runs " + s.runningBuild(eng, name, b)})
	}()
	return nil
}

// runningBuild names the build a node came up on, which is a later choice than
// asked where one was made while it was starting.
func (s *Sim) runningBuild(eng *engine.Engine, name string, asked Build) string {
	if n, ok := eng.NodeByName(name); ok {
		if with, up := eng.StartedWith(n); up && with.Version != "" {
			asked.Version, asked.Board = with.Version, with.Board
		}
	}
	return asked.Describe()
}

// runsBuild is whether a node is up on the build it is now set to run.
func runsBuild(eng *engine.Engine, name string) bool {
	if eng == nil {
		return false
	}
	n, ok := eng.NodeByName(name)
	if !ok || eng.FirmwareOf(n) == nil {
		return false
	}
	with, ok := eng.StartedWith(n)
	return ok && with == n.Spec().Firmware
}

// errMeshStarting is a single node refused because every node is being started.
var errMeshStarting = errors.New("cannot start while the firmware is starting: ask again once it has")

// awaitStart waits, within reason, for a start of the whole mesh to finish.
//
// One already under way refuses a single node, and a build change used to stop
// there: the node had been stopped, was marked as down on purpose, and stayed
// "off: stopped, or out of power" until somebody started it by hand.
func (s *Sim) awaitStart() {
	for i := 0; s.starting.Load() && i < reflashWaitSteps; i++ {
		time.Sleep(reflashWaitStep)
	}
}

// bringUpOn starts a node on the build it is now set to run, stopping it first
// if it is up on another. A start already under way when the build was chosen
// brings the node up on the build before it, so what came up is looked at
// again; a few turns are enough, and somebody choosing builds faster than a
// board boots is left on the last start rather than waited on for ever.
func (s *Sim) bringUpOn(ctx context.Context, eng *engine.Engine, name string, seed uint64) error {
	for range 4 {
		s.awaitStart()
		if runsBuild(eng, name) {
			break
		}
		_ = stopNodeOn(eng, name) // not running is not a failure: see Reflash
		// A mesh start that began in between takes the node with it, so its
		// refusal is a turn to wait, not an answer.
		if err := s.startNodeOn(ctx, eng, name, seed); err != nil && !errors.Is(err, errMeshStarting) {
			return err
		}
	}
	eng.KeepDown(name, false) // up, so its radio is on
	return nil
}
