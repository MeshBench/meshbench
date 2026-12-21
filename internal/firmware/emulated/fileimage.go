package emulated

import (
	"bytes"
	"debug/elf"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ParseIntelHex reads an Intel HEX file into the runs of flash it programs.
// Data, end-of-file and both address-extension records are read; the start
// address records say where to jump, which a board's reset vector already
// does, so they are passed over.
func ParseIntelHex(data []byte) ([]Region, error) {
	var regions []Region
	var upper uint32
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if line[0] != ':' {
			return nil, fmt.Errorf("line %d is not an Intel HEX record", i+1)
		}
		rec, err := hex.DecodeString(line[1:])
		if err != nil || len(rec) < 5 || int(rec[0])+5 != len(rec) {
			return nil, fmt.Errorf("line %d is a damaged Intel HEX record", i+1)
		}
		var sum byte
		for _, b := range rec {
			sum += b
		}
		if sum != 0 {
			return nil, fmt.Errorf("line %d fails its checksum", i+1)
		}
		payload := rec[4 : len(rec)-1]
		switch rec[3] {
		case 0:
			addr := upper + uint32(rec[1])<<8 + uint32(rec[2])
			regions = appendRun(regions, addr, payload)
		case 1:
			return needRegions(regions)
		case 2:
			upper = (uint32(payload[0])<<8 | uint32(payload[1])) << 4
		case 4:
			upper = (uint32(payload[0])<<8 | uint32(payload[1])) << 16
		}
	}
	return needRegions(regions)
}

func needRegions(r []Region) ([]Region, error) {
	if len(r) == 0 {
		return nil, fmt.Errorf("it programs nothing")
	}
	return r, nil
}

// appendRun joins a chunk onto the run it continues, as SplitUF2 does, so an
// image comes back as a few runs rather than one per record.
func appendRun(regions []Region, addr uint32, chunk []byte) []Region {
	if last := len(regions) - 1; last >= 0 && addr == regions[last].Addr+uint32(len(regions[last].Data)) {
		regions[last].Data = append(regions[last].Data, chunk...)
		return regions
	}
	return append(regions, Region{Addr: addr, Data: append([]byte(nil), chunk...)})
}

// elfRegions is what an ARM ELF puts in flash: its loaded segments at their
// load addresses, which is what a programmer writes from it.
func elfRegions(data []byte) ([]Region, error) {
	e, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var regions []Region
	for _, p := range e.Progs {
		if p.Type != elf.PT_LOAD || p.Filesz == 0 || p.Paddr >= 1<<29 {
			continue
		}
		b := make([]byte, p.Filesz)
		if _, err := p.ReadAt(b, 0); err != nil {
			return nil, err
		}
		regions = appendRun(regions, uint32(p.Paddr), b)
	}
	return needRegions(regions)
}

// nrfFlashBytes is the nRF52840's flash, the most any image for it can span.
const nrfFlashBytes = 1 << 20

// WriteBoardUF2 writes an ARM board image held as Intel HEX or an ELF as the
// UF2 an nRF52 board here starts from, so every form
// a build arrives in is laid in flash by the one path that lays a UF2. Gaps
// between runs are erased flash.
func WriteBoardUF2(src, dst string) error {
	data, err := os.ReadFile(src) //nolint:gosec // the file somebody chose to import
	if err != nil {
		return err
	}
	var regions []Region
	switch f := inspectBytes(data, strings.ToLower(filepath.Ext(src))); f.Format {
	case "hex":
		regions, err = ParseIntelHex(data)
	case "elf":
		regions, err = elfRegions(data)
	default:
		return fmt.Errorf("%s is %s, not an image for an nRF52 board", src, f.What)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	base, size := span(regions)
	if size > nrfFlashBytes {
		return fmt.Errorf("%s spans %s, more than the nRF52840's 1024 kB of flash", src, kB(size))
	}
	flat := bytes.Repeat([]byte{0xFF}, int(size))
	for _, r := range regions {
		copy(flat[r.Addr-base:], r.Data)
	}
	return WriteUF2(dst, base, flat)
}
