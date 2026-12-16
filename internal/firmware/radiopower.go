package firmware

import "encoding/binary"

// RadioPower is what the board's hardware did, timed, for the energy model to
// price: the SX1262's time in each physical state and the CPU's executed
// instructions. Times, never currents, because the currents belong to the
// board the parts sit on.
//
// Reported by Renode's radio peripheral and QEMU's SX1262 device against a
// chip of ABI 1.10 or later. The native bridge does not send it, and Reported
// is false from it: an absent ledger is not a radio that drew nothing.
type RadioPower struct {
	Reported bool
	// Microseconds in each state, in the chip's own words: cold sleep keeps
	// nothing, warm sleep keeps the configuration, and a sniff loop's sleep
	// windows are warm.
	SleepColdUs, SleepWarmUs, StbyRCUs, StbyXOSCUs, FSUs uint64
	RxBoostedUs, RxSavingUs, TxUs, CADUs                 uint64
	// TxMsByDBm is transmit time by output power, index 0 at -17 dBm.
	TxMsByDBm [40]uint32
	// Wakes from sleep the firmware caused, cold and warm, and windows a
	// sniff loop opened on its own. Each costs a start-up no state time shows.
	WakesCold, WakesWarm, SniffWindows uint32
	// CPUInstructions is what the CPU executed since the machine started, and
	// CPUMIPS the rate Renode timed them at. Zero MIPS is a machine that did
	// not say.
	CPUInstructions uint64
	CPUMIPS         uint32
	// DCDC is the regulator the firmware chose for the radio: true for DC-DC,
	// false for the LDO, which draws nearly twice as much in receive.
	DCDC bool
	// RAMUsed is the board's data RAM the firmware has written since boot,
	// a high-water mark in bytes, of RAMSize there is. Zero RAMSize is an
	// emulator that does not count it.
	RAMUsed, RAMSize uint32
}

// The power tail starts where the clock fields end, and is all or nothing.
const (
	powerTailAt  = 57
	powerTailLen = 9*8 + 3*4 + 40*4 + 8 + 4 + 1
)

// decodePower reads the power tail of a stats record, if it has one.
func decodePower(buf []byte) RadioPower {
	if len(buf) < powerTailAt+powerTailLen {
		return RadioPower{}
	}
	b := buf[powerTailAt:]
	u64 := func() uint64 { v := binary.BigEndian.Uint64(b); b = b[8:]; return v }
	u32 := func() uint32 { v := binary.BigEndian.Uint32(b); b = b[4:]; return v }
	p := RadioPower{Reported: true}
	for _, f := range []*uint64{&p.SleepColdUs, &p.SleepWarmUs, &p.StbyRCUs, &p.StbyXOSCUs,
		&p.FSUs, &p.RxBoostedUs, &p.RxSavingUs, &p.TxUs, &p.CADUs} {
		*f = u64()
	}
	p.WakesCold, p.WakesWarm, p.SniffWindows = u32(), u32(), u32()
	for i := range p.TxMsByDBm {
		p.TxMsByDBm[i] = u32()
	}
	p.CPUInstructions = u64()
	p.CPUMIPS = u32()
	p.DCDC = b[0] == 1
	if b = b[1:]; len(b) >= 8 {
		p.RAMUsed, p.RAMSize = u32(), u32()
	}
	return p
}
