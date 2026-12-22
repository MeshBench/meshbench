package emulated

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// segment is a stretch of an image and the address the chip sees it at.
type segment struct {
	addr uint32
	data []byte
}

// appSegments reads the application a merged image boots: the partition
// table at 0x8000 names it, and its header lists where each segment loads.
// An image with no table is taken to be its own bootloader.
func appSegments(flash []byte) ([]segment, error) {
	const table = 0x8000
	app := -1
	for off := table; off+32 <= len(flash) && off < table+0xc00; off += 32 {
		e := flash[off : off+32]
		if !bytes.Equal(e[:2], []byte{0xaa, 0x50}) {
			break
		}
		// type app; factory (0x00) or the first OTA slot (0x10)
		if e[2] == 0 && (e[3] == 0x00 || e[3] == 0x10) {
			if o := int(binary.LittleEndian.Uint32(e[4:])); app < 0 || e[3] == 0x00 {
				app = o
			}
		}
	}
	if app < 0 {
		return simpleBootSegments(flash)
	}
	if app+24 > len(flash) || flash[app] != espImageMagic {
		return nil, errNoApplication
	}
	segs, _, err := loadSegments(flash, app)
	return segs, err
}

const espImageMagic = 0xe9

var (
	errNoApplication = errors.New("no application in this image to look for a Bluetooth controller in")
	errCutShort      = errors.New("the application in this image is cut short")
)

// loadSegments reads the segments an image's header counts, and answers
// where the last of them ends.
func loadSegments(flash []byte, app int) ([]segment, int, error) {
	n, off := int(flash[app+1]), app+24
	segs := make([]segment, 0, n)
	for range n {
		seg, next, ok := segmentAt(flash, off)
		if !ok {
			return nil, 0, errCutShort
		}
		segs, off = append(segs, seg), next
	}
	return segs, off, nil
}

func segmentAt(flash []byte, off int) (segment, int, bool) {
	if off+8 > len(flash) {
		return segment{}, 0, false
	}
	size := int(binary.LittleEndian.Uint32(flash[off+4:]))
	if size > len(flash)-off-8 {
		return segment{}, 0, false
	}
	return segment{addr: binary.LittleEndian.Uint32(flash[off:]), data: flash[off+8 : off+8+size]}, off + 8 + size, true
}

// simpleBootSegments reads an image that is its own bootloader, which is how
// Zephyr boots an original ESP32: it sits where the ROM looks, with no
// partition table. The header counts only what the ROM loads into RAM; the
// code run from flash follows as more segments, past a checksum that rounds
// the file up to sixteen bytes, for the application to map itself.
func simpleBootSegments(flash []byte) ([]segment, error) {
	const romLooks = 0x1000
	if romLooks+24 > len(flash) || flash[romLooks] != espImageMagic {
		return nil, errNoApplication
	}
	segs, off, err := loadSegments(flash, romLooks)
	if err != nil {
		return nil, err
	}
	off += 16 - off%16
	const most = 16
	for range most {
		seg, next, ok := segmentAt(flash, off)
		if !ok || seg.addr == ^uint32(0) {
			break
		}
		if seg.addr != 0 { // zero is padding
			segs = append(segs, seg)
		}
		off = next
	}
	return segs, nil
}

// imageSegments reads the application a flash image boots, whichever way it
// boots: Espressif's bootloader and partition table, or MCUboot, which is
// how a Zephyr build for these chips is published.
func imageSegments(flash []byte) ([]segment, error) {
	if segs := mcubootSegments(flash); segs != nil {
		return segs, nil
	}
	return appSegments(flash)
}

const (
	mcubootMagic = 0x96f3b83d
	// Espressif's port of MCUboot reads where each region loads from a header
	// of its own, straight after MCUboot's.
	espLoadMagic  = 0xace637d3
	mcubootHeader = 0x20
	// A slot starts on one of these, the size of page the flash is mapped by.
	flashPage = 0x10000
)

// mcubootSegments is the code of the first MCUboot application in an image,
// or nil where it holds none.
func mcubootSegments(flash []byte) []segment {
	word := func(at int) uint32 { return binary.LittleEndian.Uint32(flash[at:]) }
	for slot := 0; slot+0x100 <= len(flash); slot += flashPage {
		load := slot + mcubootHeader
		if word(slot) != mcubootMagic || word(load) != espLoadMagic {
			continue
		}
		// Each region is where it runs, where it sits in the slot and its
		// size: IRAM first, and the mapped code ten words after it.
		var segs []segment
		for _, at := range []int{load + 2*4, load + 14*4} {
			addr, off, size := word(at), int(word(at+4)), int(word(at+8))
			if size == 0 || off > len(flash)-slot || size > len(flash)-slot-off {
				continue
			}
			segs = append(segs, segment{addr: addr, data: flash[slot+off : slot+off+size]})
		}
		return segs
	}
	return nil
}
