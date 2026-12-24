package session

import (
	"context"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// startBehind starts one node without holding the session while it comes up.
// An emulated board takes many seconds to answer, and longer to be given up
// on, and a verb that waited for it stopped the clock and the window with it.
// What came of it goes to the status line, or stays on screen as a failure.
func (s *Sim) startBehind(st *state.Store, w *state.World, name string) (any, error) {
	if s.stateOf(name) == "starting" {
		return nil, fmt.Errorf("%s is already starting", name)
	}
	if err := s.canStart(s.eng, name); err != nil {
		return nil, err
	}
	eng, seed := s.eng, w.Seed
	s.setState(name, "starting")
	w.Stats = s.nodeStats(w.Events)
	go func() {
		err := s.startNodeOn(context.Background(), eng, name, seed)
		s.setState(name, "")
		done := map[string]any{"node": name}
		if err != nil {
			done["failed"] = err.Error()
		}
		_, _ = st.Do(context.Background(), "node.start_done", done)
	}()
	return map[string]any{"starting": name}, nil
}

// canStart is every reason to refuse a start that can be known before trying.
func (s *Sim) canStart(eng *engine.Engine, name string) error {
	if err := s.nodeBuildMissing(name); err != nil {
		return err
	}
	if eng == nil {
		return ErrNoSimulation
	}
	n, ok := eng.NodeByName(name)
	if !ok {
		return noSuchNode(name)
	}
	eng.DetachStopped(name)
	if eng.FirmwareOf(n) != nil {
		return fmt.Errorf("%s is already running", name)
	}
	if s.starting.Load() {
		return fmt.Errorf("%s cannot start while the firmware is starting: ask again once it has", name)
	}
	return nil
}
