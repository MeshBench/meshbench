package firmware

import (
	"encoding/binary"
	"testing"
	"time"
)

// statsRecord is a kRadioStats payload of n bytes with IRQReads set to 7 and,
// where the record is long enough to carry it, a suppressed count of 41.
func statsRecord(n int) []byte {
	p := make([]byte, n)
	binary.BigEndian.PutUint32(p[0:], 7)
	if n >= 47 {
		binary.BigEndian.PutUint32(p[43:], 41)
	}
	return p
}

// statsAfter sends one stats record and waits for the bridge to have read it.
func statsAfter(t *testing.T, record []byte) RadioStats {
	t.Helper()
	b, err := Listen("127.0.0.1:0", "GB7XYZ")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	c := fakeRadio(t, b.Addr())
	defer func() { _ = c.Close() }()

	hdr := []byte{kindRadioStats, byte(len(record) >> 8), byte(len(record))}
	if _, err := c.Write(append(hdr, record...)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if st := b.Stats(); st.IRQReads == 7 {
			return st
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the stats record never reached the bridge")
	return RadioStats{}
}

// A chip that applies IrqMask says how much it kept out. A masked event is
// silence, so without the count a firmware that never enabled an interrupt
// and one that never had cause to see it report the same busy figures.
func TestTheSuppressedCountIsReadFromAChipThatKeepsOne(t *testing.T) {
	st := statsAfter(t, statsRecord(47))
	if !st.SuppressedReported || st.IRQSuppressed != 41 {
		t.Errorf("suppressed = %d, reported %v; want 41, true",
			st.IRQSuppressed, st.SuppressedReported)
	}
}

// An older chip ignored the mask and sends the shorter record. Its count is
// unknown rather than zero, because it had nothing to suppress.
func TestAnOlderChipLeavesTheSuppressedCountUnreported(t *testing.T) {
	st := statsAfter(t, statsRecord(43))
	if st.SuppressedReported {
		t.Errorf("a 43-byte record reported a suppressed count of %d", st.IRQSuppressed)
	}
}

// A board that runs its firmware's clock apart from the chip's says how far
// apart, and one held in lockstep says so; neither is assumed from silence.
func TestTheFirmwareClockIsReadFromTheRecordTail(t *testing.T) {
	b, _ := Listen("127.0.0.1:0", "GB7XYZ")
	defer func() { _ = b.Close() }()
	c := fakeRadio(t, b.Addr())
	defer func() { _ = c.Close() }()

	record := make([]byte, 57)
	binary.BigEndian.PutUint32(record[48:], 40000)
	binary.BigEndian.PutUint32(record[52:], 100000)
	if _, err := c.Write(append([]byte{kindRadioStats, 0, 57}, record...)); err != nil {
		t.Fatal(err)
	}
	var st RadioStats
	for i := 0; i < 200 && !st.ClockReported; i++ {
		time.Sleep(5 * time.Millisecond)
		st = b.Stats()
	}
	if !st.ClockReported || st.CPUMs != 40000 || st.ChipMs != 100000 || st.Lockstep {
		t.Fatalf("read %+v", st)
	}
	if r, ok := st.ClockRatio(); !ok || r != 0.4 {
		t.Errorf("ratio %v %v, want 0.4", r, ok)
	}
	if !st.ClockBehind() {
		t.Error("a firmware clock at 40% of the engine's is not reported behind")
	}
}

// Too early, too old, or in lockstep: none of them is a clock behind.
func TestAClockIsOnlyBehindWhenItSaysSo(t *testing.T) {
	cases := map[string]RadioStats{
		"not reported": {},
		"at boot":      {ClockReported: true, CPUMs: 1000, ChipMs: 5000},
		"keeping up":   {ClockReported: true, CPUMs: 99000, ChipMs: 100000},
		"in lockstep":  {ClockReported: true, CPUMs: 40000, ChipMs: 100000, Lockstep: true},
	}
	for name, st := range cases {
		if st.ClockBehind() {
			t.Errorf("%s reads as behind", name)
		}
	}
	if _, ok := (RadioStats{ClockReported: true, CPUMs: 1000, ChipMs: 5000}).ClockRatio(); ok {
		t.Error("a ratio is given five seconds in, while boot still dominates it")
	}
}
