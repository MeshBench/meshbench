package emulated

import (
	"os"
	"path/filepath"
	"testing"
)

// The flash a node keeps starts at the first page above its application, so a
// firmware that keeps its store lower than MeshCore's InternalFS keeps all of
// it, and never starts above InternalFS, so MeshCore keeps what it always did.
func TestKeptStorageStartsAboveTheApplication(t *testing.T) {
	cases := []struct {
		name   string
		blocks [][2]uint32 // address, then the bytes from it
		want   uint32
	}{
		{"an application ending mid-page", [][2]uint32{{0x27000, 0x8BE00}}, 0xB3000},
		{"one that runs into InternalFS", [][2]uint32{{0x26000, 0xC8000}}, 0xED000},
		{"a bootloader above it is not the application", [][2]uint32{{0x27000, 0x100}, {0xF4000, 0x100}}, 0x28000},
	}
	for _, c := range cases {
		var uf2 []byte
		for _, blk := range c.blocks {
			for off := uint32(0); off < blk[1]; off += 256 {
				uf2 = append(uf2, uf2blk(blk[0]+off, make([]byte, 256))...)
			}
		}
		path := filepath.Join(t.TempDir(), "app.uf2")
		if err := os.WriteFile(path, uf2, 0o644); err != nil {
			t.Fatal(err)
		}
		if got := (&EmulatedNode{Image: path}).storageStart(); got != c.want {
			t.Errorf("%s: kept from 0x%X, want 0x%X", c.name, got, c.want)
		}
	}
	if got := (&EmulatedNode{Image: "firmware.bin"}).storageStart(); got != nrf52StorageBase {
		t.Errorf("a whole-flash image kept from 0x%X, want InternalFS", got)
	}
}
