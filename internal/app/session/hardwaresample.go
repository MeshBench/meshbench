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
