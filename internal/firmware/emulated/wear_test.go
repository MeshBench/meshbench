package emulated

import (
	"encoding/binary"
	"os"
	"testing"
)

func TestWearIsTheBusiestSectorOfEachChip(t *testing.T) {
	e := &EmulatedNode{Dir: t.TempDir(), Emulator: Renode, QSPI: &QSPIFlash{}}
	if w := e.Wear(); len(w) != 0 {
		t.Fatalf("nothing counted yet, but %+v", w)
	}
	write := func(chip string, counts ...uint32) {
		t.Helper()
		var b []byte
		for _, n := range counts {
			b = binary.LittleEndian.AppendUint32(b, n)
		}
		if err := os.WriteFile(e.wearPath(chip), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("flash", 0, 3, 40, 0)
	e.wearAtStart = e.busiest()
	write("flash", 0, 3, 45, 1)
	write("qspi", 7)
	w := e.Wear()
	if len(w) != 2 {
		t.Fatalf("%d chips, want 2: %+v", len(w), w)
	}
	if f := w[0]; f.Busiest != 45 || f.At != 0x2000 || f.Run != 5 || f.Total != 49 || f.Worn != 3 || f.Rated != 10_000 {
		t.Errorf("internal flash: %+v", f)
	}
	if q := w[1]; q.Busiest != 7 || q.Run != 7 || q.Rated != 100_000 {
		t.Errorf("external flash: %+v", q)
	}
	e.Emulator, e.QSPI = QEMU, nil
	if w := e.Wear(); len(w) != 1 || w[0].Rated != 100_000 {
		t.Errorf("an ESP32 board: %+v", w)
	}
}
