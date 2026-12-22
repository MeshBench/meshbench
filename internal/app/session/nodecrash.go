package session

import (
	"context"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// crashOf is what a running node's console has said about crashing, for a
// backend that watches its console.
func (s *Sim) crashOf(name string, backend any) *state.NodeCrash {
	b, ok := backend.(interface {
		Crash() firmware.Crash
	})
	if !ok {
		return nil
	}
	c := b.Crash()
	if c.Count == 0 {
		return nil
	}
	out := &state.NodeCrash{Count: c.Count, Last: c.Last, Reason: c.Reason, Quiet: c.Quiet}
	if b, ok := s.before[name]; ok {
		out.Before = b.Describe()
	}
	return out
}

// registerPreviousFirmware puts a node back on the build it ran before.
func registerPreviousFirmware(st *state.Store, s *Sim) {
	st.Handle("node.previous_firmware", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "node")
		if _, ok := s.nodeByName(name); !ok {
			return nil, noSuchNode(name)
		}
		b, ok := s.before[name]
		if !ok {
			return nil, fmt.Errorf("%s has only had the one build since this network was opened", name)
		}
		if err := s.Reflash(context.Background(), st, name, b, w.Seed); err != nil {
			return nil, err
		}
		s.publishCards(w)
		w.Say(name + ": going back to " + b.Describe())
		return map[string]any{"node": name, "version": b.Version, "board": b.Board, "role": b.Role}, nil
	})
}
