package session

import (
	"context"
	"errors"
	"slices"
	"weak"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Firmware comes back by itself after a change that remade the engine.
//
// Placing a node, deleting one, changing a board or an antenna, a new seed:
// each builds a new engine, and closing the old one stops every process it
// owned. Nothing started them again, so deleting one repeater of eleven left
// eleven stopped nodes under a transport that still said playing, at 0.0x,
// for as long as anybody watched.
//
// buildSeeded notes that firmware was up. The clock holds while that note
// stands, the links are measured, and then the mesh is started again. Whether
// the run was playing is not touched, so it carries on, from the beginning,
// the moment the nodes are up - and a pause pressed meanwhile is a pause.

// noteFirmwareUp records, before an engine is closed, whether it was running
// firmware. It never clears the note: a second change made while the first is
// still coming back finds an engine with nothing running yet.
func (s *Sim) noteFirmwareUp() {
	if s.eng == nil {
		return
	}
	up, whole := s.eng.RunningNames(), s.starting.Load()
	if whole && s.startedFor == weak.Make(s.eng) {
		// A start still under way owes only the nodes it is for.
		if due := s.startDue(up); len(due) < s.firmwareNodeCount() {
			up, whole = due, false
		}
	}
	if len(up) == 0 && !whole {
		return
	}
	if !s.comeBack {
		s.wasUp, s.partUp = map[string]bool{}, !whole && len(up) < s.firmwareNodeCount()
	}
	s.comeBack = true
	for _, name := range up {
		s.wasUp[name] = true
	}
}

// startDue is the nodes that are up once the start under way is done, given
// those up already: not the ones stopped since it began.
func (s *Sim) startDue(up []string) []string {
	var due []string
	for _, n := range s.nodes {
		coming := s.startingOnly == nil || s.startingOnly[n.Name]
		if n.Kind.RunsFirmware() && !s.eng.IsKeptDown(n.Name) && (coming || slices.Contains(up, n.Name)) {
			due = append(due, n.Name)
		}
	}
	return due
}

// bringFirmwareBack starts the mesh again if a change took it down and the
// links under it are measured. Called on the store's goroutine whenever one of
// the things it waits for has just finished.
func (s *Sim) bringFirmwareBack(st *state.Store, w *state.World) {
	if !s.comeBack || s.eng == nil || s.warming() || s.starting.Load() {
		return
	}
	if !w.RealFirmware || s.firmwareNodeCount() == 0 {
		s.comeBack = false
		return
	}
	s.holdUnflashed()
	err := s.firmwareStartBlocker()
	if err != nil && (s.partUp || s.partsWait) && !slices.ContainsFunc(s.missingBuilds(), func(m missingBuild) bool { return s.wasUp[m.Node] }) {
		// It was running without those nodes before the change, so it does
		// again: one board flashed on a mesh whose builds are not here, or a
		// part just put on a bench.
		s.comeBack = false
		s.startThose(st, s.wasUp)
		return
	}
	if err != nil {
		// A build the changed network wants and this machine has not got. The
		// clock must not run on over nodes that are not there.
		s.comeBack, w.Playing = false, false
		w.Say("paused: " + err.Error())
		return
	}
	if s.partUp && !s.partsWait && !w.Playing {
		// Only some were on and nothing is running past them, so only those
		// come back: raising the masts of three nodes is not starting the rest.
		s.comeBack = false
		w.Say("the network changed, so the nodes that were on are starting again")
		s.startThose(st, s.wasUp)
		return
	}
	w.Say("the network changed, so its firmware is starting again and the run goes back to the beginning")
	s.startFirmware(st, w.Seed)
}

// PartsWait has a node added with no build here wait for it by itself, while
// the rest run on. For a bench, which is built a part at a time and offers
// what each needs; over a network, a clock running past a node that is not
// there would give an answer about some other network. Called before the
// session is given anything.
func (s *Sim) PartsWait() { s.partsWait = true }

// startThose starts the named nodes that are still in the network and down.
func (s *Sim) startThose(st *state.Store, names map[string]bool) {
	eng, seed := s.eng, s.seed
	var down []string
	for _, n := range s.nodes {
		if names[n.Name] && !slices.Contains(eng.RunningNames(), n.Name) {
			down = append(down, n.Name)
		}
	}
	if len(down) == 0 || s.starting.Swap(true) {
		return
	}
	s.startFailed, s.startedFor, s.startingOnly = "", weak.Make(eng), names
	go func() {
		ctx := context.Background()
		defer askComeBack(ctx, st)
		defer s.starting.Store(false)
		var errs []error
		for _, name := range down {
			errs = append(errs, eng.AttachOne(ctx, seed, name))
		}
		if err := errors.Join(errs...); err != nil {
			_, _ = st.Do(ctx, "firmware.failed", err.Error())
			return
		}
		_, _ = st.Do(ctx, "firmware.started", nil)
	}()
}

// registerComeBack is the note's one verb: the end of a start asks again,
// because a start that was under way when the network changed belonged to the
// engine that has gone.
func registerComeBack(st *state.Store, s *Sim) {
	st.HandleInternal("firmware.comeback", func(w *state.World, _ any) (any, error) {
		s.bringFirmwareBack(st, w)
		return nil, nil
	})
}

// askComeBack posts that verb from a worker.
func askComeBack(ctx context.Context, st *state.Store) {
	_, _ = st.Do(ctx, "firmware.comeback", nil)
}
