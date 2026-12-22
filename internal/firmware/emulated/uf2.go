package emulated

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// UF2 blocks are fixed at 512 bytes, of which at most 476 are payload. The two
// magic words are what distinguish a block from padding: a UF2 file may carry
// anything between blocks, so scanning is by magic rather than by offset.
const (
	uf2Block  = 512
	uf2Magic0 = 0x0A324655
	uf2Magic1 = 0x9E5D5157
)

// Region is one contiguous run of flash carried by a UF2, and where it goes.
//
// A UF2 is not one image. A bootloader package carries the MBR, the bootloader,
// its settings page and UICR as four separate runs, and loading the file as a
// single blob at zero puts three of them at the wrong address - which looks
// exactly like a bootloader that does not work rather than like a misread file.
type Region struct {
	Addr uint32
	Data []byte
}

// SplitUF2 reads a UF2 and returns its regions in file order.
//
// Adjacent blocks are joined, so a plain application image comes back as one
// region at its base address rather than as several thousand.
func SplitUF2(path string) ([]Region, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("firmware: reading the UF2: %w", err)
	}
	regions, err := splitUF2(data)
	if err != nil {
		return nil, fmt.Errorf("firmware: %s: %w", path, err)
	}
	return regions, nil
}

// splitUF2 is SplitUF2 on bytes already read.
func splitUF2(data []byte) ([]Region, error) {
	var regions []Region
	blocks, declared := 0, uint32(0)
	for off := 0; off+uf2Block <= len(data); off += uf2Block {
		b := data[off : off+uf2Block]
		if binary.LittleEndian.Uint32(b[0:]) != uf2Magic0 ||
			binary.LittleEndian.Uint32(b[4:]) != uf2Magic1 {
			continue
		}
		addr := binary.LittleEndian.Uint32(b[12:])
		n := binary.LittleEndian.Uint32(b[16:])
		if n > uf2Block-32 {
			return nil, fmt.Errorf("a UF2 block claims %d payload bytes", n)
		}
		chunk := b[32 : 32+n]
		blocks++
		declared = max(declared, binary.LittleEndian.Uint32(b[24:]))
		if last := len(regions) - 1; last >= 0 &&
			addr == regions[last].Addr+uint32(len(regions[last].Data)) {
			regions[last].Data = append(regions[last].Data, chunk...)
			continue
		}
		regions = append(regions, Region{Addr: addr, Data: append([]byte(nil), chunk...)})
	}
	if len(regions) == 0 {
		return nil, fmt.Errorf("it carries no UF2 blocks")
	}
	// Every block says how many the file was written with. A download that
	// stopped early is shorter than that, and boots as far as it goes.
	if uint32(blocks) < declared {
		return nil, fmt.Errorf("it is cut short: %d of its %d blocks are here, so download it again", blocks, declared)
	}
	return regions, nil
}

// UF2Base is the target address of a UF2 image's first block: where its
// application starts, read without loading the rest of the image.
func UF2Base(path string) (uint32, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("firmware: reading the UF2: %w", err)
	}
	defer f.Close()
	b := make([]byte, uf2Block)
	for {
		if _, err := io.ReadFull(f, b); err != nil {
			return 0, fmt.Errorf("firmware: %s carries no UF2 blocks", path)
		}
		if binary.LittleEndian.Uint32(b[0:]) == uf2Magic0 && binary.LittleEndian.Uint32(b[4:]) == uf2Magic1 {
			return binary.LittleEndian.Uint32(b[12:]), nil
		}
	}
}

// uf2Payload is what each block carries when this writes one, the size every
// UF2 writer uses so a block never straddles a flash page boundary.
const uf2Payload = 256

// uf2FamilyNRF52840 is the family ID a UF2 bootloader checks before it
// accepts a block, from the UF2 specification's list.
const uf2FamilyNRF52840 = 0xADA52840

// WriteUF2 writes data at base as an nRF52840 UF2, the form MeshCore
// publishes nRF52 builds in, so a build read back out of a board's flash is
// stored like one downloaded.
func WriteUF2(path string, base uint32, data []byte) error {
	n := (len(data) + uf2Payload - 1) / uf2Payload
	out := make([]byte, 0, n*uf2Block)
	for i := 0; i < n; i++ {
		blk := make([]byte, uf2Block)
		chunk := data[i*uf2Payload : min((i+1)*uf2Payload, len(data))]
		binary.LittleEndian.PutUint32(blk[0:], uf2Magic0)
		binary.LittleEndian.PutUint32(blk[4:], uf2Magic1)
		binary.LittleEndian.PutUint32(blk[8:], 0x2000) // the family ID is present
		binary.LittleEndian.PutUint32(blk[12:], base+uint32(i*uf2Payload))
		binary.LittleEndian.PutUint32(blk[16:], uf2Payload)
		binary.LittleEndian.PutUint32(blk[20:], uint32(i))
		binary.LittleEndian.PutUint32(blk[24:], uint32(n))
		binary.LittleEndian.PutUint32(blk[28:], uf2FamilyNRF52840)
		copy(blk[32:], chunk)
		for j := 32 + len(chunk); j < 32+uf2Payload; j++ {
			blk[j] = 0xFF
		}
		binary.LittleEndian.PutUint32(blk[508:], 0x0AB16F30)
		out = append(out, blk...)
	}
	return os.WriteFile(path, out, 0o644)
}
