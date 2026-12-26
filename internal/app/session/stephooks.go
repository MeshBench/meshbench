package session

import (
	"context"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// AddStepHook runs f after every engine step, on the store's goroutine, for
// a domain whose state follows the run's clock rather than anybody asking -
// a battery that goes flat goes flat whether or not a window is open. f is
// called every step, so it keeps its own pace.
func (s *Sim) AddStepHook(f func(w *state.World)) {
	s.stepHooks = append(s.stepHooks, f)
}

// refreshStats reads what every node is doing, and puts away the notice that
// one did not start once it is running: the notice stayed on screen over the
// board it named, working.
func (s *Sim) refreshStats(w *state.World) {
	w.Stats = s.nodeStats(w.Events)
	w.DismissStarted()
}

// StopFirmware takes a node's firmware down, as node.stop does, saying why.
func (s *Sim) StopFirmware(w *state.World, name, why string) error {
	if err := s.stopNode(name); err != nil {
		return err
	}
	s.refreshStats(w)
	w.Say(name + " stopped: " + why)
	return nil
}

// StartFirmware brings a node's firmware back, as node.start does, saying why.
func (s *Sim) StartFirmware(w *state.World, name, why string) error {
	if err := s.startNode(context.Background(), name, w.Seed); err != nil {
		return err
	}
	s.refreshStats(w)
	w.Say(name + " started: " + why)
	return nil
}
