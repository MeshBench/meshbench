package session

import "github.com/MeshBench/meshbench/internal/firmware"

// HardwareSample is one node's hardware ledger as its board last reported it:
// the radio's time in each physical state and the CPU's executed instructions,
// with the engine time they had reached and the board they ran on.
type HardwareSample struct {
	Power  firmware.RadioPower
	ChipMs uint32
	Board  string
}

// HardwareSample reports what the node's emulated hardware has timed, or false
// from a node whose backend does not send it: native nodes, and an emulated
// board against a chip older than the ledger or a QEMU without the record.
func (s *Sim) HardwareSample(name string) (HardwareSample, bool) {
	en, ok := s.liveEngine().NodeByName(name)
	if !ok || en.Firmware == nil || en.Firmware.Bridge == nil {
		return HardwareSample{}, false
	}
	st := en.Firmware.Bridge.Stats()
	if !st.Power.Reported || !st.ClockReported {
		return HardwareSample{}, false
	}
	spec, _ := s.nodeByName(name)
	return HardwareSample{Power: st.Power, ChipMs: st.ChipMs, Board: spec.Firmware.Board}, true
}

// BoardStorage reports the node's persistent stores and how full each is, or
// nothing from a backend that cannot read them. Apart from HardwareSample
// because it needs no ledger from the chip: it is read from the files the
// emulator keeps the stores in.
func (s *Sim) BoardStorage(name string) []firmware.Store {
	en, ok := s.liveEngine().NodeByName(name)
	if !ok || en.Firmware == nil {
		return nil
	}
	b, ok := en.Firmware.Backend.(interface{ Storage() []firmware.Store })
	if !ok {
		return nil
	}
	return b.Storage()
}

// BoardWear is how worn the node's flash chips are, and how long the board has
// run on its own clock, or nothing from a backend that does not count.
func (s *Sim) BoardWear(name string) ([]firmware.Wear, uint64) {
	en, ok := s.liveEngine().NodeByName(name)
	if !ok || en.Firmware == nil {
		return nil, 0
	}
	b, ok := en.Firmware.Backend.(interface{ Wear() []firmware.Wear })
	if !ok {
		return nil, 0
	}
	h, _ := s.HardwareSample(name)
	return b.Wear(), uint64(h.ChipMs)
}
