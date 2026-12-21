package session

import (
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// NodeSpec is the session's copy of one node, for the split-out domains.
func (s *Sim) NodeSpec(name string) (scenario.Node, bool) { return s.nodeByName(name) }

// SetNodeLinux gives a node its own Linux launch, or nil to run its build as
// the build is set up. Kept in the scenario, so a saved fixture carries it,
// and handed to the engine, which starts the node from its own copy.
func (s *Sim) SetNodeLinux(name string, l *firmware.LinuxLaunch) error {
	for i := range s.nodes {
		if s.nodes[i].Name != name {
			continue
		}
		s.nodes[i].Firmware.Linux = l
		if s.eng != nil {
			s.eng.PinLinux(name, l)
		}
		return nil
	}
	return noSuchNode(name)
}
