package emulated

import (
	"encoding/binary"
	"io"
	"os"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// storeBlock is the erase block every store here is counted in: the sector of
// the nRF52's flash, of the SPI NOR chips, and of SPIFFS and LittleFS on an
// ESP32.
const storeBlock = 4096

// storeRescan is how often a store that keeps changing is read again. The
// card is 64 MB, and reading it every second a board writes would cost more
// than the board.
const storeRescan = 10 * time.Second

// The ESP-IDF partition types a firmware keeps data in.
const (
	partTypeData    = 0x01
	partSubNVS      = 0x02
	partSubFAT      = 0x81
	partSubSPIFFS   = 0x82
	partSubLittleFS = 0x83
)

// region is part of a file to count, and what it is called.
type region struct {
	key, label, note string
	path             string
	at, size         int64
	// spiffs counts by the filesystem's own page table rather than by block:
	// SPIFFS stamps every block when it formats, so a fresh one reads as full.
	spiffs bool
}

// Storage reports the board's persistent stores, read from the files the
// emulator keeps them in, so what it says is what the firmware wrote and
// survives a restart wherever the store does.
func (e *EmulatedNode) Storage() []firmware.Store {
	var out []firmware.Store
	for _, r := range e.storeRegions() {
		used, ok := countUsed(r)
		if !ok {
			continue
		}
		how := ". Counted in blocks written, so a deleted file keeps its blocks until they are reused"
		if r.spiffs {
			how = ". Counted in the pages SPIFFS holds live"
		}
		out = append(out, firmware.Store{Key: r.key, Label: r.label, Note: r.note + how, Used: used, Size: r.size})
	}
	return out
}

func (e *EmulatedNode) storeRegions() []region {
	e.mu.Lock()
	flash := e.flashFile
	e.mu.Unlock()
	var rs []region
	if e.Emulator == QEMU {
		if flash != "" {
			rs = append(rs, espPartitions(flash)...)
		}
	} else {
		rs = append(rs, region{key: "fs", label: "Files", path: e.keptStorage(), size: int64(nrf52StorageEnd - e.storageStart()),
			note: "The firmware's own storage in the chip's flash, above the application: its identity, preferences, contacts and channels"})
		if e.BoardBootloader != "" {
			rs = append(rs, region{key: "flash", label: "Whole flash", path: e.keptFlash(), size: nrf52FlashBytes,
				note: "The chip's flash as its bootloader last left it, with any build it took over the air"})
		}
		if e.QSPI != nil {
			rs = append(rs, region{key: "ext_flash", label: "External flash", path: e.keptQSPI(), size: int64(e.QSPI.SizeBytes),
				note: "The board's separate flash chip, where the firmware keeps what does not fit inside the processor"})
		}
	}
	if e.CardPath != "" {
		rs = append(rs, region{key: "card", label: "Card", path: e.CardPath, size: cardBytes,
			note: "The card in the board's slot"})
	}
	return rs
}

// espPartitions are the data partitions an ESP32 flash image's table declares.
func espPartitions(path string) []region {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	tbl := make([]byte, partitionEntries*partitionEntrySize)
	n, _ := f.ReadAt(tbl, partitionTableOffset)
	var rs []region
	for i := 0; i+partitionEntrySize <= n; i += partitionEntrySize {
		p := tbl[i : i+partitionEntrySize]
		if p[0] != partitionMagic[0] || p[1] != partitionMagic[1] {
			break
		}
		if p[2] != partTypeData {
			continue
		}
		r := region{path: path, at: int64(binary.LittleEndian.Uint32(p[4:8])), size: int64(binary.LittleEndian.Uint32(p[8:12]))}
		switch p[3] {
		case partSubNVS:
			r.key, r.label, r.note = "nvs", "Settings store", "The ESP32's key-value store, where the system and some libraries keep settings"
		case partSubSPIFFS, partSubLittleFS, partSubFAT:
			r.spiffs = p[3] == partSubSPIFFS
			r.key, r.label, r.note = "fs", "Files", "The firmware's own filesystem in flash: its identity, preferences, contacts and channels"
		default:
			continue
		}
		rs = append(rs, r)
	}
	return rs
}

// counted is the last count of a region, kept so an unchanged file is not
// read again and a changing one at most every storeRescan.
type counted struct {
	mod  time.Time
	at   time.Time
	used int64
}

var (
	countsMu sync.Mutex
	counts   = map[region]counted{}
)

func countUsed(r region) (int64, bool) {
	st, err := os.Stat(r.path)
	if err != nil {
		return 0, false
	}
	countsMu.Lock()
	c, ok := counts[r]
	countsMu.Unlock()
	if ok && (c.mod.Equal(st.ModTime()) || time.Since(c.at) < storeRescan) {
		return c.used, true
	}
	used, err := usedBlocks(r)
	if err != nil {
		return 0, false
	}
	countsMu.Lock()
	counts[r] = counted{mod: st.ModTime(), at: time.Now(), used: used}
	countsMu.Unlock()
	return used, true
}

// usedBlocks counts the bytes in blocks that are neither all ones nor all
// zeros. Past the end of the file is erased: a kept store is only as long as
// what was written.
func usedBlocks(r region) (int64, error) {
	f, err := os.Open(r.path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, storeBlock)
	var used int64
	for off := int64(0); off < r.size; off += storeBlock {
		n, err := f.ReadAt(buf, r.at+off)
		switch {
		case r.spiffs:
			used += spiffsUsed(buf[:n])
		case n > 0 && written(buf[:n]):
			used += storeBlock
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}
	}
	return min(used, r.size), nil
}

func written(b []byte) bool {
	ones, zeros := true, true
	for _, c := range b {
		ones = ones && c == 0xFF
		zeros = zeros && c == 0
		if !ones && !zeros {
			return true
		}
	}
	return false
}

// The layout the Arduino core's SPIFFS is built with: 256-byte pages, the
// first of each block a lookup table of 16-bit object IDs, one per page after
// it. An ID of all ones is a free page and zero a deleted one.
const (
	spiffsPage      = 256
	spiffsDataPages = storeBlock/spiffsPage - 1
)

// spiffsUsed is the bytes in a SPIFFS block's pages that hold a live object.
func spiffsUsed(blk []byte) int64 {
	var used int64
	for i := 0; i < spiffsDataPages && 2*i+2 <= len(blk); i++ {
		if id := binary.LittleEndian.Uint16(blk[2*i:]); id != 0xFFFF && id != 0 {
			used += spiffsPage
		}
	}
	return used
}
