package engine

import (
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// PinFirmware changes which build a node will run the next time it starts,
// and reports how many nodes it changed.
//
// This exists because the engine keeps its own copy of every node's spec,
// taken when the network was built. A pin set anywhere else - the library
// panel, the control socket, a script - lands in the session's scenario and
// in what the interface draws, and the two of them agreed with each other
// while disagreeing with the copy that actually starts processes. The symptom
// was a library saying 273 nodes run v1.17.1 and a start that asked for
// v1.17.0, which sends whoever sees it looking in the catalogue rather than
// at the pin.
//
// A node that is already running keeps running what it started with; the pin
// applies at its next start, which is what "will run next time" means.
func (e *Engine) PinFirmware(name, version string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	for _, nd := range e.nodes {
		if name != "" && nd.specRef().Name != name {
			continue
		}
		if nd.specRef().Firmware.Version == version {
			continue
		}
		nd.changeSpec(func(s *scenario.Node) { s.Firmware.Version = version })
		n++
	}
	return n
}

// SetCard changes what is in a node's card slot, so the engine's own copy of
// the scenario agrees with the one the panels draw.
//
// Held here as well as in the session because the engine is what actually
// starts a machine: without this the slot would be changed in the interface,
// agree with itself everywhere, and the next start would fit the card the run
// was opened with.
func (e *Engine) SetCard(name string, fitted bool, file string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, nd := range e.nodes {
		if nd.specRef().Name != name {
			continue
		}
		nd.changeSpec(func(s *scenario.Node) {
			s.Card = scenario.CardFitted
			if !fitted {
				s.Card = scenario.CardEmpty
			}
			s.CardFile = file
		})
	}
}

// PinBoard changes which hardware a node's build is for, alongside the pin
// above.
//
// Separate from PinFirmware because a version can change without the hardware
// doing so, and because the engine's copy of the spec is what decides which
// backend a node gets: an emulated board or a build for this machine. A pin
// that moved the version and left the board behind produced exactly that
// mismatch - a host build asked to run under an emulator, or the reverse.
func (e *Engine) PinBoard(name, board string, role scenario.Role) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	for _, nd := range e.nodes {
		if name != "" && nd.specRef().Name != name {
			continue
		}
		nd.changeSpec(func(s *scenario.Node) {
			s.Firmware.Board = board
			if role != "" {
				s.Firmware.Role = role
				s.Kind = s.Kind.Running(role)
			}
		})
		n++
	}
	return n
}

// PinBlank makes a node a blank board of the named hardware: its flash
// erased, so it runs what a flasher writes onto it.
func (e *Engine) PinBlank(name, board string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, nd := range e.nodes {
		if nd.specRef().Name == name {
			nd.changeSpec(func(s *scenario.Node) {
				s.Firmware = scenario.FirmwareRef{Board: board, Blank: true}
			})
		}
	}
}

// PinLinux gives a node its own Linux launch, or nil to run its build as the
// build is set up, so the engine's copy of the scenario starts it the way the
// panels say.
func (e *Engine) PinLinux(name string, l *firmware.LinuxLaunch) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, nd := range e.nodes {
		if nd.specRef().Name == name {
			nd.changeSpec(func(s *scenario.Node) { s.Firmware.Linux = l })
		}
	}
}
