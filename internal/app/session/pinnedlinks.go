// Measured links, set from the workbench.
//
// A fixture can carry pinned links; these verbs are how the Link panel pins
// the pair it is showing, or lets one go, on the open network. The pins are
// the session's, so a save writes them back and a sweep cell prices the pair
// as the session does.
package session

import (
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func registerPinnedLinks(st *state.Store, s *Sim) {
	st.Handle("link.pin", func(w *state.World, p any) (any, error) {
		a, _ := stringField(p, "a")
		b, _ := namedField(p, "b")
		db, ok := numField(p, "loss_db")
		if a == "" || b == "" || !ok {
			return nil, fmt.Errorf("link.pin needs the two node names and loss_db")
		}
		note, _ := namedField(p, "note")
		next := append(withoutPin(s.pinned, a, b),
			scenario.PinnedLink{A: a, B: b, LossDB: db, Note: strings.TrimSpace(note)})
		if err := scenario.CheckPinnedLinks(s.nodes, next); err != nil {
			return nil, err
		}
		if err := s.setPins(st, w, next); err != nil {
			return nil, err
		}
		w.Say(fmt.Sprintf("link %s - %s pinned at %.1f dB", a, b, db))
		return map[string]any{"pinned": len(s.pinned)}, nil
	})
	st.Handle("link.unpin", func(w *state.World, p any) (any, error) {
		a, _ := stringField(p, "a")
		b, _ := namedField(p, "b")
		next := withoutPin(s.pinned, a, b)
		if len(next) == len(s.pinned) {
			return nil, fmt.Errorf("the link %s - %s is not pinned", a, b)
		}
		if err := s.setPins(st, w, next); err != nil {
			return nil, err
		}
		w.Say(fmt.Sprintf("link %s - %s back on the model", a, b))
		return map[string]any{"pinned": len(s.pinned)}, nil
	})
}

// withoutPin is pins less any pin on the pair a, b, in either order.
func withoutPin(pins []scenario.PinnedLink, a, b string) []scenario.PinnedLink {
	k := scenario.PairKey(a, b)
	out := make([]scenario.PinnedLink, 0, len(pins))
	for _, p := range pins {
		if scenario.PairKey(p.A, p.B) != k {
			out = append(out, p)
		}
	}
	return out
}

// setPins makes pins the open network's: on the engine as it runs, or built
// into one when there is none yet.
func (s *Sim) setPins(st *state.Store, w *state.World, pins []scenario.PinnedLink) error {
	s.pinned, w.PinnedLinks = pins, pins
	if len(s.nodes) == 0 {
		return nil
	}
	// Changed in place on a running engine: a rebuild restarts every node's
	// firmware, and a link is not a reason to do that.
	if s.eng != nil {
		s.eng.SetPinnedLinks(pins)
		w.Links = nil
		s.warm(st, len(s.nodes))
		return nil
	}
	if err := s.rebuild(w); err != nil {
		return err
	}
	w.Links = nil
	s.warm(st, len(s.nodes))
	return nil
}

// PinnedLoss is the measured loss on the pair a, b, if one is pinned.
func PinnedLoss(pins []scenario.PinnedLink, a, b string) (scenario.PinnedLink, bool) {
	k := scenario.PairKey(a, b)
	for _, p := range pins {
		if scenario.PairKey(p.A, p.B) == k {
			return p, true
		}
	}
	return scenario.PinnedLink{}, false
}
