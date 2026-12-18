package emulated

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// A flash image with an NVS and a SPIFFS partition, one block written in the
// first and three live pages in the second, reads as exactly that.
func TestStorageCountsTheBlocksWrittenInEachDataPartition(t *testing.T) {
	img := bytes.Repeat([]byte{0xFF}, 0x40000)
	entry := func(i int, typ, sub byte, at, size uint32) {
		e := img[partitionTableOffset+i*partitionEntrySize:]
		e[0], e[1], e[2], e[3] = partitionMagic[0], partitionMagic[1], typ, sub
		binary.LittleEndian.PutUint32(e[4:], at)
		binary.LittleEndian.PutUint32(e[8:], size)
	}
	entry(0, partTypeData, partSubNVS, 0x10000, 0x5000)
	entry(1, 0x00, 0x10, 0x20000, 0x10000) // the application: not data
	entry(2, partTypeData, partSubSPIFFS, 0x30000, 0x10000)
	img[0x11000] = 1
	// Every SPIFFS block is stamped when it is formatted; three pages hold
	// objects, one in the first block and two in the second, and one was
	// deleted.
	for blk := 0x30000; blk < 0x40000; blk += storeBlock {
		img[blk+0xFE], img[blk+0xFF] = 0x20, 0x14
	}
	copy(img[0x30000:], []byte{0x01, 0x80, 0x00, 0x00})
	copy(img[0x31000:], []byte{0x02, 0x80, 0x02, 0x00})
	path := filepath.Join(t.TempDir(), "flash.bin")
	if err := os.WriteFile(path, img, 0o644); err != nil {
		t.Fatal(err)
	}
	e := &EmulatedNode{Emulator: QEMU, flashFile: path}
	got := map[string][2]int64{}
	for _, s := range e.Storage() {
		got[s.Key] = [2]int64{s.Used, s.Size}
	}
	want := map[string][2]int64{"nvs": {4096, 0x5000}, "fs": {3 * spiffsPage, 0x10000}}
	if len(got) != len(want) || got["nvs"] != want["nvs"] || got["fs"] != want["fs"] {
		t.Fatalf("stores = %v, want %v", got, want)
	}
}

// A kept nRF52 store shorter than its region counts what is there; the rest
// was never written.
func TestStorageOfAShortKeptFileIsWhatItHolds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "k.bin")
	b := append(bytes.Repeat([]byte{7}, storeBlock), bytes.Repeat([]byte{0xFF}, storeBlock)...)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if used, _ := countUsed(region{path: path, size: 0x7000}); used != storeBlock {
		t.Fatalf("used = %d, want %d", used, storeBlock)
	}
}
