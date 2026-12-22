package session

import (
	"fmt"
	"os"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// noteRemoved remembers the nodes a change takes out of the network, whole, so
// nodes.undelete can put them back. Asked of buildSeeded, which every way of
// removing one passes through: a delete, a cut to a study area, a trim.
func (s *Sim) noteRemoved(next []scenario.Node) {
	have := make(map[string]bool, len(next))
	for _, n := range next {
		have[n.Name] = true
	}
	var gone []scenario.Node
	for _, n := range s.nodes {
		if !have[n.Name] {
			gone = append(gone, n)
		}
	}
	if len(gone) > 0 {
		s.removed = gone
	}
}

func registerRemovedNodes(st *state.Store, s *Sim) {
	st.Handle("nodes.undelete", func(w *state.World, _ any) (any, error) {
		if len(s.removed) == 0 {
			return nil, control.WithCode(control.Conflict, fmt.Errorf("nothing has been removed from this network to put back"))
		}
		nodes := append([]scenario.Node(nil), s.nodes...)
		back := []string{}
		for _, n := range s.removed {
			if !s.hasNode(n.Name) {
				nodes, back = append(nodes, n), append(back, n.Name)
			}
		}
		s.removed = nil
		s.relay(st, w, nodes)
		w.Say("put back " + strings.Join(namedFew(back), ", "))
		return map[string]any{"restored": back, "nodes": len(nodes)}, nil
	})

	st.Handle("node.rename", func(w *state.World, p any) (any, error) {
		from, _ := stringField(p, "node")
		to, _ := namedField(p, "to")
		to = strings.TrimSpace(to)
		if err := usableName(to); err != nil {
			return nil, err
		}
		if !s.hasNode(from) {
			return nil, noSuchNode(from)
		}
		if from == to {
			return map[string]any{"node": to, "was": from}, nil
		}
		if s.hasNode(to) {
			return nil, control.WithCode(control.Conflict, fmt.Errorf("there is already a node called %q", to))
		}
		s.rename(st, w, from, to)
		w.Say(from + " is now " + to)
		return map[string]any{"node": to, "was": from}, nil
	})
}

// relay puts a changed list of nodes in place: the engine, the world's copy,
// and the links measured again.
func (s *Sim) relay(st *state.Store, w *state.World, nodes []scenario.Node) {
	s.buildSeeded(nodes, s.freqMHz, s.seed)
	w.Nodes, w.Links = keepSelected(w.Nodes, stateNodes(nodes)), nil
	s.warm(st, len(nodes))
}

// rename carries a node's new name to everything that finds it by name: the
// links measured to it, its scheduled traffic, the checks that name it, and
// the folder its settings live in - without which it would come back as a
// factory-fresh board with somebody else's name.
func (s *Sim) rename(st *state.Store, w *state.World, from, to string) {
	nodes := append([]scenario.Node(nil), s.nodes...)
	for i := range nodes {
		if nodes[i].Name == from {
			nodes[i].Name = to
		}
	}
	pins := append([]scenario.PinnedLink(nil), s.pinned...)
	for i := range pins {
		pins[i].A, pins[i].B = renamed(pins[i].A, from, to), renamed(pins[i].B, from, to)
	}
	s.pinned, w.PinnedLinks = pins, pins
	for i := range w.Sends {
		w.Sends[i].Node = renamed(w.Sends[i].Node, from, to)
	}
	for i := range w.Assertions {
		w.Assertions[i].Node = renamed(w.Assertions[i].Node, from, to)
	}
	if sp, ok := s.supplies[from]; ok {
		s.supplies[to] = sp
		delete(s.supplies, from)
	}
	// In the published list too, so what was selected still is.
	for i := range w.Nodes {
		w.Nodes[i].Name = renamed(w.Nodes[i].Name, from, to)
	}
	s.dropCompanion(from)
	// The engine goes first, because it holds the files open.
	was := s.removed
	s.relay(st, w, nodes)
	s.removed = was
	if _, err := os.Stat(firmware.NodeWorkDir(to)); os.IsNotExist(err) {
		_ = os.Rename(firmware.NodeWorkDir(from), firmware.NodeWorkDir(to))
	}
}

func renamed(have, from, to string) string {
	if have == from {
		return to
	}
	return have
}

// dropCompanion lets go of one node's companion port and what was read off it.
func (s *Sim) dropCompanion(name string) {
	if c, ok := s.comps[name]; ok {
		if c.release != nil {
			c.release()
		}
		delete(s.comps, name)
	}
}
