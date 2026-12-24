package session

import (
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// MoveNode puts a node somewhere else, everywhere its position is kept: the
// row the map draws, the scenario the planner and a rebuild read, the engine
// that prices its links, and the key the measured matrix is filed under.
//
// The key is the one that lasts. A warm files what it measured under the key
// it started with, so a node moved without re-keying put its links from the
// new place on disk under the old place's name, and every later opening of the
// network as it was drawn read them back as its own.
func (s *Sim) MoveNode(w *state.World, i int, lat, lon float64) {
	w.Nodes[i].Lat, w.Nodes[i].Lon = lat, lon
	if j, ok := s.NodeIndex(w.Nodes[i].Name); ok {
		// Replaced rather than written through: a warm may be reading the
		// slice's nodes on its own goroutine.
		nodes := append([]scenario.Node(nil), s.nodes...)
		nodes[j].Position.Lat, nodes[j].Position.Lon = lat, lon
		s.nodes = nodes
		s.reFingerprint()
	}
	if s.eng != nil {
		s.eng.SetNodePosition(i, lat, lon)
	}
}
