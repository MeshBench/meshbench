package session

import (
	"context"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// cuttable is a backend whose board can lose power part way through writing to
// its flash.
type cuttable interface {
	CutPower(when string) error
	CutDuring() string
	Exited() <-chan struct{}
}

// registerCutPower: a board's power going without warning, which is where a
// save half done comes from. node.stop is the tidy way.
func registerCutPower(st *state.Store, s *Sim) {
	st.Handle("node.cut_power", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "node")
		when, given := namedField(p, "when")
		if !given {
			when = "now"
		}
		b, err := s.cuttableBoard(name)
		if err != nil {
			return nil, err
		}
		switch when {
		case "now":
			if err := b.CutPower(when); err != nil {
				return nil, err
			}
			return s.powerGone(w, name, b)
		case "erase", "write":
			if err := b.CutPower(when); err != nil {
				return nil, err
			}
			gone := b.Exited()
			go func() {
				<-gone
				if b.CutDuring() != "" {
					_, _ = st.Do(context.Background(), "node.power_gone", name)
				}
			}()
			return map[string]any{"node": name, "waiting": when}, nil
		case "never":
			if err := b.CutPower(""); err != nil {
				return nil, err
			}
			return map[string]any{"node": name, "waiting": ""}, nil
		}
		return nil, fmt.Errorf("when is now, erase, write or never, not %q", when)
	})
	st.HandleInternal("node.power_gone", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "node")
		b, err := s.cuttableBoard(name)
		if err != nil {
			return nil, err
		}
		if b.CutDuring() == "" {
			return nil, nil
		}
		return s.powerGone(w, name, b)
	})
}

func (s *Sim) cuttableBoard(name string) (cuttable, error) {
	eng := s.liveEngine()
	if eng == nil {
		return nil, ErrNoSimulation
	}
	n, ok := eng.NodeByName(name)
	if !ok {
		return nil, noSuchNode(name)
	}
	if n.Firmware == nil {
		return nil, fmt.Errorf("%s is not running", name)
	}
	b, ok := n.Firmware.Backend.(cuttable)
	if !ok {
		return nil, fmt.Errorf("%s is not an emulated board, so it has no flash to interrupt: node.stop stops it", name)
	}
	return b, nil
}

// powerGone takes down a board whose power has been cut, and says where the cut
// landed.
func (s *Sim) powerGone(w *state.World, name string, b cuttable) (any, error) {
	if err := s.stopNode(name); err != nil {
		return nil, err
	}
	s.refreshStats(w)
	during := b.CutDuring()
	if during == "" {
		w.Say(name + " lost power")
	} else {
		w.Say(name + " lost power in the middle of " + during)
	}
	return map[string]any{"node": name, "during": during}, nil
}
