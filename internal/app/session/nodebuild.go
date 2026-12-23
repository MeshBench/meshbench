package session

import (
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// refreshNodeBuild copies a node's build and kind to the list the window reads.
func (s *Sim) refreshNodeBuild(w *state.World, name string) {
	for i := range s.nodes {
		if s.nodes[i].Name != name {
			continue
		}
		for j := range w.Nodes {
			if w.Nodes[j].Name == name {
				w.Nodes[j].Firmware = s.nodes[i].Firmware.Version
				w.Nodes[j].Board = s.nodes[i].Firmware.Board
				w.Nodes[j].Kind = string(s.nodes[i].Kind)
			}
		}
		return
	}
}

// setFirmware records the build a node is to run, and with it what the node
// is: a companion given a repeater's firmware is a repeater.
func (s *Sim) setFirmware(name string, b Build) error {
	for i := range s.nodes {
		if s.nodes[i].Name == name {
			fw := s.nodes[i].Firmware
			was := Build{Version: fw.Version, Board: fw.Board, Role: string(fw.Role)}
			if was.Version != "" && (was.Version != b.Version || was.Board != b.Board) {
				if s.before == nil {
					s.before = map[string]Build{}
				}
				s.before[name] = was
			}
			s.nodes[i].Firmware.Version = b.Version
			// Cleared rather than left alone when a host build is chosen: a
			// node that keeps a board from its last image would try to run the
			// new one under an emulator it was never built for.
			s.nodes[i].Firmware.Board = b.Board
			if b.Role != "" {
				s.nodes[i].Firmware.Role = scenario.Role(b.Role)
				s.nodes[i].Kind = s.nodes[i].Kind.Running(scenario.Role(b.Role))
			}
			// The engine keeps its own copy; see Engine.PinFirmware.
			if s.eng != nil {
				s.eng.PinFirmware(name, b.Version)
				s.eng.PinBoard(name, b.Board, scenario.Role(b.Role))
			}
			return nil
		}
	}
	return noSuchNode(name)
}
