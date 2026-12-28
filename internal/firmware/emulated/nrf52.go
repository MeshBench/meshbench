package emulated

import (
	"crypto/sha256"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/firmware/emulated/renode"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
)

// An nRF52 board boots MBR, then SoftDevice, then the application, and the
// published images carry only the last of those. The rest of this file is what
// stands in for a flashed board.
const (
	nrf52FlashBytes = 1024 * 1024
	// nrf52StorageBase is where the Adafruit core's InternalFS starts, the
	// lowest a node's kept storage ever begins.
	nrf52StorageBase = 0xED000
	// nrf52StorageEnd is where the board's bootloader starts, and the kept
	// storage ends.
	nrf52StorageEnd = 0xF4000
	nrf52UICRBase   = 0x10001000
	nrf52UICRBytes  = 0x1000
	nrf52FICRBase   = 0x10000000
)

// SoftDeviceHex finds the fetched SoftDevice for a version, or "" if it is not
// there.
//
// The directory layout is the downloader's, and the file is found by extension
// rather than by name: Nordic's own filename is the downloader's business, and
// spelling it in two places is how the two drift apart without either being
// wrong.
func SoftDeviceHex(dir, name, version string) string {
	found, err := filepath.Glob(filepath.Join(dir, name+"-"+version, "*.hex"))
	if err != nil || len(found) == 0 {
		return ""
	}
	sort.Strings(found)
	return found[0]
}

// softDeviceBase maps an application's base address to the SoftDevice it was
// linked above.
//
// The application's base *is* the version: an image at 0x26000 pairs with s140
// v6.1.1, which ends at 0x025DE8; one at 0x27000 pairs with v7.x, which ends at
// 0x026498 and would overlap a 0x26000 application. Pairing them wrongly is not
// a subtle failure - the application calls into the SoftDevice by supervisor
// call, and without a matching one it executes whatever fill pattern is there.
var softDeviceBase = map[uint32]string{
	0x26000: "6.1.1",
	0x27000: "7.x",
}

// renodeFlash returns the monitor commands that put this node's flash where the
// boot chain expects it, and the files those commands read.
//
// Erased flash is not tidiness. The MBR decides whether a bootloader and a
// parameter page exist by testing words against 0xFFFFFFFF, and Renode's memory
// starts at zero - so on a bare machine every such test answers "present, at
// address 0" and it dereferences a null pointer as a structure. That one
// difference is what made the published images look unrunnable.
func (e *EmulatedNode) renodeFlash() (string, error) {
	if err := e.forgetOtherBoard(); err != nil {
		return "", err
	}
	if err := e.forgetOtherBootloader(); err != nil {
		return "", err
	}
	regions, err := e.flashRegions()
	if err != nil {
		return "", err
	}
	erased := filepath.Join(e.Dir, "erased_flash.bin")
	if err := writeFill(erased, nrf52FlashBytes); err != nil {
		return "", err
	}
	uicr := filepath.Join(e.Dir, "erased_uicr.bin")
	if err := writeFill(uicr, nrf52UICRBytes); err != nil {
		return "", err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "sysbus LoadBinary @%s 0x0\n", renode.Path(erased))
	fmt.Fprintf(&b, "sysbus LoadBinary @%s 0x%X\n", renode.Path(uicr), nrf52UICRBase)
	for _, r := range regions.parts {
		path := r.path
		if path == "" {
			path = filepath.Join(e.Dir, fmt.Sprintf("flash_%08x.bin", r.addr))
			if err := os.WriteFile(path, r.data, 0o644); err != nil {
				return "", fmt.Errorf("firmware: writing a flash region: %w", err)
			}
		}
		fmt.Fprintf(&b, "sysbus LoadBinary @%s 0x%X\n", renode.Path(path), r.addr)
	}

	// The whole flash as a bootloader last left it, over the image: an
	// application it took over the air stays the board's application until
	// the board is pinned to another build. See NRF52840_NVMC.KeepWhole.
	if kept := e.keptFlash(); e.BoardBootloader != "" && fileExists(kept) {
		fmt.Fprintf(&b, "sysbus LoadBinary @%s 0x0\n", renode.Path(kept))
	}

	// What the board holds beneath the application, over the maker's: a
	// bootloader and SoftDevice an update put there stay when the build
	// changes, as they do on the board.
	board, err := e.boardRegions()
	if err != nil {
		return "", err
	}
	for _, r := range board {
		fmt.Fprintf(&b, "sysbus LoadBinary @%s 0x%X\n", renode.Path(r.path), r.addr)
	}
	secure, err := e.secureSettingsRegions(regions, board != nil)
	if err != nil {
		return "", err
	}
	for _, r := range secure {
		fmt.Fprintf(&b, "sysbus LoadBinary @%s 0x%X\n", renode.Path(r.path), r.addr)
	}

	// What the firmware stored last time, over the erased pages, when it was
	// this same build: see NRF52840_NVMC.Keep. A different build is a board
	// reflashed, and starts with nothing, as the QEMU boards do.
	//
	// A file kept before the region reached below InternalFS is InternalFS
	// alone, and goes back where it always did.
	if kept := e.keptStorage(); fileExists(kept) {
		at := e.storageStart()
		if fi, err := os.Stat(kept); err == nil && fi.Size() == nrf52StorageEnd-nrf52StorageBase {
			at = nrf52StorageBase
		}
		fmt.Fprintf(&b, "sysbus LoadBinary @%s 0x%X\n", renode.Path(kept), at)
	}

	// SP and PC come from the vector table of whatever boots first, which is
	// the MBR at zero and not the application. Setting only VectorTableOffset
	// leaves SP uninitialised and the firmware faults within 45 instructions
	// pushing an exception frame onto a bogus stack.
	b.WriteString("cpu VectorTableOffset 0x0\n")
	// The instructions a second the chip gets through, from the energy
	// model's nRF52840 so that the time the emulator gives an instruction and
	// the time the power figures charge for it are the same number. Renode's
	// default is 100, half again more than a 64 MHz chip could manage, and
	// since MeshCore's idle loop never sleeps - it yields through PendSV on
	// every pass, polling the USB serial - every extra instruction a
	// millisecond is spent spinning, and slows the run besides.
	fmt.Fprintf(&b, "cpu PerformanceInMips %g\n", energy.MCUs["nRF52840"].MIPS)
	b.WriteString("cpu SP `sysbus ReadDoubleWord 0x0`\n")
	b.WriteString("cpu PC `sysbus ReadDoubleWord 0x4`\n")
	b.WriteString(e.ficrWrites())
	// Held in the bootloader, as a flasher's 1200-baud touch leaves it: the
	// Adafruit bootloader reads GPREGRET at reset, and 0x4E is its serial
	// DFU, where a flasher's packets are taken.
	if e.Bootloader {
		fmt.Fprintf(&b, "sysbus WriteDoubleWord 0x%X 0x4E\n", nrf52GPREGRET)
	}
	return b.String(), nil
}

type flashRegion struct {
	addr uint32
	data []byte
	path string // set when the bytes are already a file worth loading directly
}

// flashPlan is everything that goes into flash, in the order it is laid down.
type flashPlan struct {
	parts []flashRegion
	// app is the application alone, from its first byte, for a bootloader
	// that records what it may start.
	app []byte
}

// flashRegions is where the image is taken apart, and where a missing
// SoftDevice is refused by name rather than booted into a fill pattern.
func (e *EmulatedNode) flashRegions() (flashPlan, error) {
	if e.Image == "" && e.Emulator == Renode {
		return e.blankRegions()
	}
	switch strings.ToLower(filepath.Ext(e.Image)) {
	case ".uf2":
	case ".bin":
		// A whole flash image, already at its addresses.
		return flashPlan{parts: []flashRegion{{addr: 0, path: e.Image}}}, nil
	default:
		// A release carries assets that are not flash images at all - a DFU
		// .zip most of all. Loaded at zero one of those is not firmware, and
		// the board that results looks broken rather than misfed.
		return flashPlan{}, fmt.Errorf(
			"firmware: %s is not a flash image (.uf2 or .bin)", e.Image)
	}
	regions, err := SplitUF2(e.Image)
	if err != nil {
		return flashPlan{}, err
	}
	plan := flashPlan{parts: make([]flashRegion, 0, len(regions))}
	for _, r := range regions {
		plan.parts = append(plan.parts, flashRegion{addr: r.Addr, data: r.Data})
	}
	base := plan.parts[0].addr
	if base == 0 {
		return plan, nil
	}
	want, known := softDeviceBase[base]
	if !known {
		return flashPlan{}, fmt.Errorf(
			"firmware: %s starts at 0x%X, which matches no SoftDevice we know", e.Image, base)
	}
	under, err := e.underApplication(want)
	if err != nil {
		return flashPlan{}, err
	}
	// Underneath the application, and first, so the MBR's vector table is what
	// the CPU takes its stack pointer and entry from.
	plan.parts = append(under.parts, plan.parts...)
	if e.BoardBootloader == "" {
		return plan, nil
	}
	plan.app = laidFrom(regions, base)
	plan.parts = append(plan.parts, appValid(uint32(len(plan.app))))
	return plan, nil
}

// ficrWrites fills the factory information registers.
//
// Plausible and non-zero rather than a specific die: zero is what breaks the
// firmware, and a realistic constant is what fixes it. The device ID is derived
// from the node's name because the firmware derives its identity from it - one
// constant here and every emulated node in a network is the same node.
func (e *EmulatedNode) ficrWrites() string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(e.NodeName))
	id := h.Sum64()

	regs := map[uint32]uint32{
		0x060: uint32(id),
		0x064: uint32(id >> 32),
		// The flash's geometry: 256 pages of 4 kB. The SoftDevice checks
		// every page it is asked to erase or write against these, and with
		// both reading zero there was no flash at all - every
		// sd_flash_page_erase answered NRF_ERROR_FORBIDDEN, LittleFS could not
		// format, and nothing a node stored survived a reboot (#565).
		0x010: 0x00001000, // CODEPAGESIZE
		0x014: 0x00000100, // CODESIZE
		0x0A0: 0x00000000, // DEVICEADDRTYPE - public
		0x0A4: uint32(id ^ 0xA1B2C3D4),
		0x0A8: uint32(id>>32) & 0xFFFF,
		0x100: 0x00052840, // INFO.PART - nRF52840
		0x104: 0x41414141, // INFO.VARIANT - "AAAA"
		0x108: 0x00002004, // INFO.PACKAGE - aQFN73
		0x10C: 0x00000040, // INFO.RAM - 256 kB
		0x110: 0x00000100, // INFO.FLASH - 1 MB
		// The part and revision codes Nordic's errata tables and SoftDevices
		// key on: 8 is the nRF52840, 3 its revision 2, the one on the boards
		// emulated here. Zero breaks MeshCore's boot path, and any other part
		// code is a chip without USB: a SoftDevice then leaves the POWER USB
		// events uncleared while a bootloader has their interrupts on, and
		// the board spends the rest of its life in that handler.
		0x130: 0x00000008,
		0x134: 0x00000003,
	}
	for i := uint32(0); i < 4; i++ {
		regs[0x080+4*i] = 0x11111111 * (i + 1) // ER[0..3]
		regs[0x090+4*i] = 0x22222222 * (i + 1) // IR[0..3]
	}
	// TRNG90B, the random number generator's calibration: blank, as a part
	// that was not calibrated reads, and Nordic's crypto library then uses its
	// own figures. Zero tells it to collect no bytes, and it gives up.
	for off := uint32(0xC00); off < 0xC20; off += 4 {
		regs[off] = 0xFFFFFFFF
	}

	offs := make([]uint32, 0, len(regs))
	for off := range regs {
		offs = append(offs, off)
	}
	sortUint32(offs)

	var b strings.Builder
	for _, off := range offs {
		fmt.Fprintf(&b, "sysbus WriteDoubleWord 0x%08X 0x%08X\n", nrf52FICRBase+off, regs[off])
	}
	return b.String()
}

func sortUint32(x []uint32) {
	for i := 1; i < len(x); i++ {
		for j := i; j > 0 && x[j] < x[j-1]; j-- {
			x[j], x[j-1] = x[j-1], x[j]
		}
	}
}

// writeFill lays down n bytes of 0xFF, which is what erased flash reads as.
func writeFill(path string, n int) error {
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = 0xFF
	}
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		return fmt.Errorf("firmware: writing erased flash: %w", err)
	}
	return nil
}

// SoftDeviceDir is where the downloader caches SoftDevices.
//
// Off the cache root rather than the firmware directory, because that is where
// the thing that fetches them puts them - and a reader that invents its own
// path finds an empty directory and reports a download that did happen as one
// that did not.
func SoftDeviceDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return filepath.Join("meshbench", "softdevice")
	}
	return filepath.Join(dir, "meshbench", "softdevice")
}

// storageStart is where the flash a node keeps between starts begins: the
// first page above its application, so whatever the firmware stores there
// survives, wherever it chose to put it. MeshCore keeps its files in the
// Adafruit core's InternalFS, 28 kB below the bootloader; mesh-rs keeps a
// 256 kB store at 0xB3000; a board keeps both, and so does this. Never above
// InternalFS's start, so a MeshCore build keeps what it always kept.
func (e *EmulatedNode) storageStart() uint32 {
	start := uint32(nrf52StorageBase)
	if !strings.EqualFold(filepath.Ext(e.Image), ".uf2") {
		return start
	}
	regions, err := SplitUF2(e.Image)
	if err != nil {
		return start
	}
	var end uint32
	for _, r := range regions {
		if top := r.Addr + uint32(len(r.Data)); r.Addr < nrf52StorageBase && top > end {
			end = top
		}
	}
	if end = (end + 0xFFF) &^ 0xFFF; end != 0 && end < start {
		start = end
	}
	return start
}

// keptStorage is where this node's filesystem is kept between starts, named for
// the build so another build does not inherit it.
func (e *EmulatedNode) keptStorage() string { return e.keptFor("storage") }

// keptFlash is where the whole of this node's flash is kept once a bootloader
// has written to it, named for the build in the same way.
func (e *EmulatedNode) keptFlash() string { return e.keptFor("flash") }

func (e *EmulatedNode) keptFor(what string) string {
	sum := sha256.Sum256([]byte(e.Image))
	if b, err := os.ReadFile(e.Image); err == nil {
		sum = sha256.Sum256(b)
	}
	return filepath.Join(e.Dir, fmt.Sprintf("%s-%x.bin", what, sum[:6]))
}

// SoftDeviceMissing is the s140 version an nRF52 image is linked above when
// that SoftDevice has not been fetched, or "" when the image needs none or it
// is already here. The same test the boot makes, asked before booting, so a
// run can say what to download instead of failing part way through starting.
func SoftDeviceMissing(image string) string {
	if !strings.EqualFold(filepath.Ext(image), ".uf2") {
		return ""
	}
	base, err := UF2Base(image)
	if err != nil || base == 0 {
		return ""
	}
	want, known := softDeviceBase[base]
	if !known || SoftDeviceHex(SoftDeviceDir(), "s140", want) != "" {
		return ""
	}
	return want
}
