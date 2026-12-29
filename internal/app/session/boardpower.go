package session

// SetBoardPower is what a node's emulated board finds on its battery and USB
// connections: now if it is running, and when it next starts. Zero volts is
// the board's own pack, full.
func (s *Sim) SetBoardPower(name string, volts float64, usb bool) {
	i, ok := s.NodeIndex(name)
	if !ok {
		return
	}
	n := &s.Nodes()[i]
	n.CellV, n.NoUSBCable = volts, !usb
	if eng := s.Engine(); eng != nil {
		eng.SetBoardPower(name, volts, usb)
	}
}

// PowerOnBoard starts a node's emulated board as from no power at all.
func (s *Sim) PowerOnBoard(name string) error {
	return s.liveEngine().PowerOnBoard(name)
}

// SwitchedOff reports whether a node's firmware has switched its chip off,
// which leaves the emulator running and the board doing nothing.
func (s *Sim) SwitchedOff(name string) bool {
	en, ok := s.liveEngine().NodeByName(name)
	if !ok || en.Firmware == nil {
		return false
	}
	b, ok := en.Firmware.Backend.(interface{ SwitchedOff() bool })
	return ok && b.SwitchedOff()
}
