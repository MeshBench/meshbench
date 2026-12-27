package emulated

import (
	"archive/zip"
	"bytes"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileFacts is what a file somebody chose says about itself, read from its
// bytes rather than its name: a name says what its author meant it for, and
// the header says what it will actually do on a chip.
type FileFacts struct {
	// Format is uf2, bin, hex, elf, zip, exe or unknown.
	Format string `json:"format"`
	// Chip is what the file is built for, where it says: nRF52840, ESP32,
	// ESP32-S3, ARM Cortex-M where an ARM image does not name its part, or a
	// computer's architecture for a host build.
	Chip string `json:"chip,omitempty"`
	// Base is where the first byte goes in flash, for a board image.
	Base uint32 `json:"base"`
	// Image is how many bytes of flash it fills, from its base.
	Image int64 `json:"image"`
	Bytes int64 `json:"bytes"`
	// Host marks a program for a computer rather than a board, with the
	// system it is built for and whether it brings its own libraries.
	Host   bool   `json:"host,omitempty"`
	OS     string `json:"os,omitempty"`
	Static bool   `json:"static,omitempty"`
	// Partitions is an ESP32 image's partition table, which is what makes a
	// whole flash image rather than an application on its own.
	Partitions bool `json:"partitions,omitempty"`
	// Joined marks an ESP32 application whose bootloader and partition table
	// are beside it, as a build leaves them, so the three make a whole flash.
	Joined bool `json:"joined,omitempty"`
	// Package is what an update package carries, for a .zip.
	Package []string `json:"package,omitempty"`
	// What is the one line a person reads.
	What string `json:"what"`
}

// uf2Families are the family IDs of the UF2 specification's list that a board
// here could be, by the name its profile gives the part.
var uf2Families = map[uint32]string{
	0xADA52840: "nRF52840",
	0x621E937A: "nRF52833",
	0x1C5F21B0: "ESP32",
	0xC47E5767: "ESP32-S3",
	0xBFDD4EEE: "ESP32-S2",
	0xD42BA06C: "ESP32-C3",
	0xE48BFF56: "RP2040",
}

// espChips is the chip ID in an ESP image's extended header.
var espChips = map[uint16]string{0: "ESP32", 2: "ESP32-S2", 5: "ESP32-C3", 9: "ESP32-S3", 12: "ESP32-C2", 13: "ESP32-C6"}

// anyESP32 is an image whose header does not say which of the family it is.
const anyESP32 = "ESP32 family"

// maxInspect is the most of a file read to answer what it is. Larger than any
// flash a board here has, so a whole image is always read whole.
const maxInspect = 64 << 20

// InspectFile reads a file somebody chose and says what it is. A file that
// cannot be read, or is none of these, answers with Format unknown and the
// reason in What, because the caller is a table row and that is its answer.
func InspectFile(path string) FileFacts {
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		return FileFacts{Format: "unknown", What: "cannot be read"}
	}
	if st.Size() > maxInspect {
		return FileFacts{Format: "unknown", Bytes: st.Size(), What: "larger than any flash a board here has"}
	}
	data, err := os.ReadFile(path) //nolint:gosec // the file somebody chose to import
	if err != nil {
		return FileFacts{Format: "unknown", What: "cannot be read"}
	}
	f := inspectBytes(data, strings.ToLower(filepath.Ext(path)))
	f = f.withParts(path, data)
	f.Bytes = st.Size()
	return f
}

func inspectBytes(data []byte, ext string) FileFacts {
	switch {
	case len(data) >= uf2Block && binary.LittleEndian.Uint32(data) == uf2Magic0 &&
		binary.LittleEndian.Uint32(data[4:]) == uf2Magic1:
		return uf2Facts(data)
	case bytes.HasPrefix(data, []byte("\x7FELF")):
		return elfFacts(data)
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		return zipFacts(data)
	case bytes.HasPrefix(data, []byte("MZ")):
		return peFacts(data)
	case isMachO(data):
		return machoFacts(data)
	case ext == ".hex" || bytes.HasPrefix(data, []byte(":")):
		if regions, err := ParseIntelHex(data); err == nil {
			return armFacts(FileFacts{Format: "hex"}, regions, "Intel HEX")
		}
		return FileFacts{Format: "unknown", What: "not a firmware file MeshBench can read"}
	}
	return binFacts(data)
}

func uf2Facts(data []byte) FileFacts {
	f := FileFacts{Format: "uf2"}
	if binary.LittleEndian.Uint32(data[8:])&0x2000 != 0 {
		f.Chip = uf2Families[binary.LittleEndian.Uint32(data[28:])]
	}
	regions, err := splitUF2(data)
	if err != nil {
		return FileFacts{Format: "unknown", What: err.Error()}
	}
	if f.Chip == "" {
		f.Chip = "ARM Cortex-M"
	}
	return armFacts(f, regions, "UF2")
}

// armFacts fills in a board image laid out as regions: where it starts, how
// much flash it spans, and what that start says about what lies beneath it.
func armFacts(f FileFacts, regions []Region, kind string) FileFacts {
	if f.Chip == "" {
		f.Chip = "ARM Cortex-M"
	}
	f.Base, f.Image = span(regions)
	switch sd, ok := softDeviceBase[f.Base]; {
	case ok:
		f.What = fmt.Sprintf("%s application linked above SoftDevice s140 %s, %s", kind, sd, kB(f.Image))
	case f.Base == 0:
		f.What = fmt.Sprintf("%s image from the start of flash, %s", kind, kB(f.Image))
	default:
		f.What = fmt.Sprintf("%s image at 0x%X, %s", kind, f.Base, kB(f.Image))
	}
	return f
}

func span(regions []Region) (base uint32, size int64) {
	base = ^uint32(0)
	var end uint32
	for _, r := range regions {
		base = min(base, r.Addr)
		end = max(end, r.Addr+uint32(len(r.Data)))
	}
	return base, int64(end - base)
}

func binFacts(data []byte) FileFacts {
	f := FileFacts{Format: "bin", Image: int64(len(data))}
	if mb, err := ClassifyESPImage(data); err == nil {
		hdr := 0
		if data[0] != 0xE9 {
			hdr = 0x1000
		}
		f.Chip = espChips[binary.LittleEndian.Uint16(data[hdr+12:])]
		if f.Chip == "" {
			f.Chip = anyESP32
		}
		f.Partitions = HasPartitionTable(data)
		if f.Partitions {
			f.What = fmt.Sprintf("whole %s flash image (%d MB flash)", f.Chip, mb)
		} else {
			f.What = fmt.Sprintf("%s application on its own, with no partition table", f.Chip)
		}
		return f
	}
	// An ARM image from the start of flash opens with its vector table: the
	// stack pointer in RAM, then a reset handler in flash with the Thumb bit.
	if len(data) >= 8 {
		sp, reset := binary.LittleEndian.Uint32(data), binary.LittleEndian.Uint32(data[4:])
		if sp>>28 == 2 && reset&1 == 1 && reset < 1<<20 {
			return armFacts(f, []Region{{Addr: 0, Data: data}}, "Flash")
		}
	}
	f.Format, f.What = "unknown", "not an image MeshBench recognises: no ESP32 header and no ARM vector table"
	return f
}

func elfFacts(data []byte) FileFacts {
	e, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return FileFacts{Format: "unknown", What: "a damaged ELF file"}
	}
	f := FileFacts{Format: "elf"}
	switch e.Machine {
	case elf.EM_ARM:
		var regions []Region
		for _, p := range e.Progs {
			if p.Type == elf.PT_LOAD && p.Filesz > 0 && p.Paddr < 1<<29 {
				regions = append(regions, Region{Addr: uint32(p.Paddr), Data: make([]byte, p.Filesz)})
			}
		}
		if len(regions) == 0 {
			return FileFacts{Format: "elf", Chip: "ARM", What: "an ARM ELF with nothing to put in flash"}
		}
		return armFacts(f, regions, "ARM ELF")
	case elf.EM_XTENSA:
		f.Chip, f.What = "Xtensa", "an ESP32 ELF: a board starts from the merged .bin its build makes beside it"
		return f
	}
	f.Host, f.OS, f.Chip = true, "linux", elfArch(e.Machine)
	f.Static = true
	for _, p := range e.Progs {
		if p.Type == elf.PT_INTERP {
			f.Static = false
		}
	}
	link := "linked against the system's libraries"
	if f.Static {
		link = "static"
	}
	f.What = fmt.Sprintf("Linux program for %s, %s", f.Chip, link)
	return f
}

func elfArch(m elf.Machine) string {
	switch m {
	case elf.EM_X86_64:
		return "x86-64"
	case elf.EM_AARCH64:
		return "arm64"
	case elf.EM_RISCV:
		return "riscv64"
	}
	return strings.TrimPrefix(m.String(), "EM_")
}

func peFacts(data []byte) FileFacts {
	p, err := pe.NewFile(bytes.NewReader(data))
	if err != nil {
		return FileFacts{Format: "unknown", What: "not a firmware file MeshBench can read"}
	}
	arch := map[uint16]string{pe.IMAGE_FILE_MACHINE_AMD64: "x86-64", pe.IMAGE_FILE_MACHINE_ARM64: "arm64"}[p.Machine]
	return FileFacts{Format: "exe", Host: true, OS: "windows", Chip: arch, What: "Windows program for " + orUnknown(arch)}
}

func isMachO(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	m := binary.LittleEndian.Uint32(data)
	return m == macho.Magic64 || m == macho.MagicFat || binary.BigEndian.Uint32(data) == macho.MagicFat
}

func machoFacts(data []byte) FileFacts {
	f := FileFacts{Format: "exe", Host: true, OS: "darwin"}
	if m, err := macho.NewFile(bytes.NewReader(data)); err == nil {
		f.Chip = map[macho.Cpu]string{macho.CpuAmd64: "x86-64", macho.CpuArm64: "arm64"}[m.Cpu]
	} else if fat, err := macho.NewFatFile(bytes.NewReader(data)); err == nil {
		f.Chip = "universal"
		_ = fat.Close()
	}
	f.What = "macOS program for " + orUnknown(f.Chip)
	return f
}

// zipFacts reads an update package's manifest: what it carries, and so what
// it is for. It is sent to a running board, never laid in flash.
func zipFacts(data []byte) FileFacts {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return FileFacts{Format: "unknown", What: "a damaged .zip"}
	}
	f := FileFacts{Format: "zip", What: "a .zip with no manifest.json, so not an update package"}
	for _, e := range z.File {
		if e.Name != "manifest.json" {
			continue
		}
		r, err := e.Open()
		if err != nil {
			return f
		}
		var b bytes.Buffer
		_, _ = b.ReadFrom(r)
		_ = r.Close()
		for _, part := range []string{"softdevice_bootloader", "bootloader", "softdevice", "application"} {
			if bytes.Contains(b.Bytes(), []byte(`"`+part+`"`)) {
				f.Package = append(f.Package, strings.ReplaceAll(part, "_", " and "))
			}
		}
		f.Chip = "nRF52"
		f.What = "an nRF52 update package (" + strings.Join(f.Package, ", ") + ")"
	}
	return f
}

func orUnknown(s string) string {
	if s == "" {
		return "an unknown processor"
	}
	return s
}

func kB(n int64) string { return fmt.Sprintf("%d kB", (n+1023)/1024) }
