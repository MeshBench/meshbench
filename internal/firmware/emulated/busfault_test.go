package emulated

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBusFaultsAreCountedAsTheLogGrows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "emulator.log")
	write := func(s string, flag int) {
		t.Helper()
		f, err := os.OpenFile(path, flag|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString(s); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
	}
	var b busFaults
	if c := b.read(path); c.Count != 0 {
		t.Fatalf("no log yet, but %+v", c)
	}
	const fault = "[ERROR] noMemoryAboveRam: bus fault: read of 0x20040000, where the chip has nothing\n"
	write("[INFO] started\n"+fault+fault[:20], os.O_APPEND)
	if c := b.read(path); c.Count != 1 || c.Last != "Bus fault: read of 0x20040000, where the chip has nothing" {
		t.Fatalf("after one fault: %+v", c)
	}
	write(fault[20:], os.O_APPEND)
	if c := b.read(path); c.Count != 2 {
		t.Fatalf("after two faults: %+v", c)
	}
	write("[INFO] started again\n", os.O_TRUNC)
	if c := b.read(path); c.Count != 0 {
		t.Fatalf("a fresh log still counts %+v", c)
	}
}
