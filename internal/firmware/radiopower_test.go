package firmware

import (
	"encoding/binary"
	"testing"
)

// The tail as Renode's peripheral writes it, field by field, so a layout that
// drifts on either side fails here rather than as a plausible wrong current.
func TestThePowerTailReadsAsRenodeWritesIt(t *testing.T) {
	buf := make([]byte, powerTailAt, powerTailAt+powerTailLen)
	for i := uint64(1); i <= 9; i++ {
		buf = binary.BigEndian.AppendUint64(buf, i*1000)
	}
	buf = binary.BigEndian.AppendUint32(buf, 2)
	buf = binary.BigEndian.AppendUint32(buf, 3)
	buf = binary.BigEndian.AppendUint32(buf, 4)
	for i := uint32(0); i < 40; i++ {
		buf = binary.BigEndian.AppendUint32(buf, i)
	}
	buf = binary.BigEndian.AppendUint64(buf, 123456789)
	buf = binary.BigEndian.AppendUint32(buf, 100)
	buf = append(buf, 1)

	p := decodePower(buf)
	if !p.Reported || p.SleepColdUs != 1000 || p.CADUs != 9000 || p.TxUs != 8000 {
		t.Fatalf("states read wrong: %+v", p)
	}
	if p.WakesCold != 2 || p.WakesWarm != 3 || p.SniffWindows != 4 {
		t.Errorf("wakes read wrong: %d %d %d", p.WakesCold, p.WakesWarm, p.SniffWindows)
	}
	if p.TxMsByDBm[39] != 39 || p.CPUInstructions != 123456789 || p.CPUMIPS != 100 || !p.DCDC {
		t.Errorf("tail read wrong: %+v", p)
	}
	if decodePower(buf[:len(buf)-1]).Reported {
		t.Error("a record one byte short claimed a ledger")
	}
	if p.RAMSize != 0 {
		t.Errorf("RAM read from a record that has none: %d", p.RAMSize)
	}
	buf = binary.BigEndian.AppendUint32(buf, 70000)
	buf = binary.BigEndian.AppendUint32(buf, 0x170000)
	if p = decodePower(buf); p.RAMUsed != 70000 || p.RAMSize != 0x170000 {
		t.Errorf("RAM read wrong: %d of %d", p.RAMUsed, p.RAMSize)
	}
}
