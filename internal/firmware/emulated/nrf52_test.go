package emulated

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeUF2(t *testing.T, base uint32) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.uf2")
	if err := os.WriteFile(path, uf2blk(base, []byte{1, 2, 3, 4}), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// A node that boots into a fill pattern looks like a broken emulator, so the
// missing SoftDevice has to be refused by name instead.
func TestFlashRefusesAMissingSoftDeviceByName(t *testing.T) {
	e := &EmulatedNode{Image: writeUF2(t, 0x26000), SoftDeviceDir: t.TempDir()}
	_, err := e.flashRegions()
	if err == nil {
		t.Fatal("an image linked above an absent SoftDevice was accepted")
	}
	if !strings.Contains(err.Error(), "6.1.1") {
		t.Errorf("the refusal does not name the version: %v", err)
	}
}

func TestFlashRefusesAnUnknownBase(t *testing.T) {
	e := &EmulatedNode{Image: writeUF2(t, 0x31000), SoftDeviceDir: t.TempDir()}
	if _, err := e.flashRegions(); err == nil {
		t.Fatal("an image at an unrecognised base was accepted")
	}
}

// An image based at zero is a whole flash image and needs nothing under it.
func TestFlashTakesAZeroBasedImageAlone(t *testing.T) {
	e := &EmulatedNode{Image: writeUF2(t, 0)}
	plan, err := e.flashRegions()
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.parts) != 1 || plan.parts[0].addr != 0 {
		t.Errorf("a zero-based image did not come back as one region at zero: %+v", plan.parts)
	}
}

// One constant device ID would give every emulated nRF52 node in a network the
// same identity, which reads as a mesh problem and is not one.
func TestFICRDeviceIDFollowsTheNodeName(t *testing.T) {
	a := (&EmulatedNode{NodeName: "n1"}).ficrWrites()
	b := (&EmulatedNode{NodeName: "n2"}).ficrWrites()
	if a == b {
		t.Fatal("two nodes were given the same factory device ID")
	}
	if a != (&EmulatedNode{NodeName: "n1"}).ficrWrites() {
		t.Error("the same node name produced two different device IDs")
	}
	if !strings.Contains(a, "0x10000060") {
		t.Error("DEVICEID[0] was not written")
	}
}

// The SoftDevice arrives as a .hex and has to end up as flat bytes under the
// application, at the addresses the file names.
func TestFlashLaysTheSoftDeviceUnderTheApplication(t *testing.T) {
	dir := t.TempDir()
	sd := filepath.Join(dir, "s140-6.1.1")
	if err := os.MkdirAll(sd, 0o755); err != nil {
		t.Fatal(err)
	}
	// Four bytes at 0x0000 and one at 0x0010, which is inside the joining
	// stride, so they come back as one region with erased fill between.
	//
	// The trailing byte of each record is its Intel HEX checksum, and it is
	// checked now, so these are the real ones rather than filler.
	hexFile := ":04000000DEADBEEFC4\n:0100100042AD\n:00000001FF\n"
	if err := os.WriteFile(filepath.Join(sd, "s140_nrf52_6.1.1_softdevice.hex"),
		[]byte(hexFile), 0o644); err != nil {
		t.Fatal(err)
	}

	e := &EmulatedNode{Image: writeUF2(t, 0x26000), SoftDeviceDir: dir}
	plan, err := e.flashRegions()
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.parts) != 2 {
		t.Fatalf("got %d regions, want the SoftDevice and the application", len(plan.parts))
	}
	if plan.parts[0].addr != 0 {
		t.Errorf("the SoftDevice is at 0x%X, want 0x0", plan.parts[0].addr)
	}
	if plan.parts[1].addr != 0x26000 {
		t.Errorf("the application is at 0x%X, want 0x26000", plan.parts[1].addr)
	}
	got := plan.parts[0].data
	if len(got) != 17 {
		t.Fatalf("the SoftDevice region is %d bytes, want 17", len(got))
	}
	// Erased flash, not zero: the MBR tests words against 0xFFFFFFFF to decide
	// what exists, and a zeroed gap answers "present, at address zero".
	if got[4] != 0xFF {
		t.Errorf("the gap was filled with 0x%02X, want 0xFF", got[4])
	}
	if got[16] != 0x42 {
		t.Errorf("the byte at 0x10 is 0x%02X, want 0x42", got[16])
	}
}

// The SoftDevice checks every flash operation against the flash's geometry,
// and with CODEPAGESIZE and CODESIZE reading zero it forbade every one (#565).
func TestFICRSaysHowBigTheFlashIs(t *testing.T) {
	w := (&EmulatedNode{NodeName: "n1"}).ficrWrites()
	for _, want := range []string{"0x10000010 0x00001000", "0x10000014 0x00000100"} {
		if !strings.Contains(w, "sysbus WriteDoubleWord "+want) {
			t.Errorf("FICR does not write %s:\n%s", want, w)
		}
	}
}

// Zero in the random number generator's calibration tells Nordic's crypto
// library to collect no bytes, and Meshtastic then had no random numbers (#831).
func TestFICRLeavesTheRandomNumberCalibrationBlank(t *testing.T) {
	w := (&EmulatedNode{NodeName: "n1"}).ficrWrites()
	for off := 0xC00; off < 0xC20; off += 4 {
		if want := fmt.Sprintf("0x%08X 0xFFFFFFFF", 0x10000000+off); !strings.Contains(w, want) {
			t.Errorf("FICR does not write %s", want)
		}
	}
}

// A kept file of InternalFS alone, from before the region reached below it,
// goes back where it was taken from.
func TestKeptInternalFSFromAnOlderBenchGoesBackWhereItWas(t *testing.T) {
	e := &EmulatedNode{Image: writeUF2(t, 0), Dir: t.TempDir()}
	if err := os.WriteFile(e.keptStorage(), make([]byte, 0x7000), 0o644); err != nil {
		t.Fatal(err)
	}
	if script, _ := e.renodeFlash(); !strings.Contains(script, e.keptStorage()+" 0xED000") {
		t.Errorf("an older bench's files are not loaded where they were kept:\n%s", script)
	}
}

// What the firmware stored goes back into flash at the next start of the same
// build, and a different build starts with nothing (#565).
func TestKeptStorageComesBackForTheSameBuild(t *testing.T) {
	dir := t.TempDir()
	e := &EmulatedNode{Image: writeUF2(t, 0), Dir: dir}
	script, err := e.renodeFlash()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(script, e.keptStorage()) {
		t.Fatalf("nothing was kept, yet storage is loaded:\n%s", script)
	}
	if err := os.WriteFile(e.keptStorage(), []byte{1}, 0o644); err != nil {
		t.Fatal(err)
	}
	// From the first page above the application, which here ends at 4 bytes.
	if script, _ = e.renodeFlash(); !strings.Contains(script, e.keptStorage()+" 0x1000") {
		t.Errorf("the kept storage is not loaded:\n%s", script)
	}
	other := &EmulatedNode{Image: writeUF2(t, 0x0), Dir: dir}
	if err := os.WriteFile(other.Image, uf2blk(0, []byte{9, 9, 9, 9}), 0o644); err != nil {
		t.Fatal(err)
	}
	if other.keptStorage() == e.keptStorage() {
		t.Error("another build would inherit this one's storage")
	}
}

// A board's bootloader file carries a SoftDevice of its own. Only its own
// pages are laid down, with the settings page that tells it the application
// is valid, so it boots the application rather than waiting for one.
func TestABoardBootloaderAddsOnlyItsOwnPages(t *testing.T) {
	dir := t.TempDir()
	sd := filepath.Join(dir, "s140-6.1.1")
	if err := os.MkdirAll(sd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sd, "sd.hex"),
		[]byte(":04000000DEADBEEFC4\n:00000001FF\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	boot := filepath.Join(dir, "boot.hex")
	if err := os.WriteFile(boot, []byte(":020000001122CB\n:02000004000FEB\n"+
		":04400000AABBCCDDAE\n:00000001FF\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := &EmulatedNode{Image: writeUF2(t, 0x26000), SoftDeviceDir: dir, BoardBootloader: boot}
	plan, err := e.flashRegions()
	if err != nil {
		t.Fatal(err)
	}
	var at []uint32
	for _, p := range plan.parts {
		at = append(at, p.addr)
	}
	want := []uint32{0, 0xF4000, 0x26000, nrf52BootSettings}
	if fmt.Sprint(at) != fmt.Sprint(want) {
		t.Fatalf("regions at %X, want %X", at, want)
	}
	if plan.parts[0].data[0] != 0xDE {
		t.Error("the bootloader file's own SoftDevice was laid over Nordic's")
	}
	if plan.parts[3].data[0] != 0x01 {
		t.Error("the settings page does not say bank 0 holds a valid application")
	}
}

// A bootloader file that is a whole factory image brings its own SoftDevice,
// and that one is laid rather than Nordic's download: an update's init packet
// names the SoftDevice it needs, and the bootloader checks it.
func TestABootloaderWithItsOwnSoftDeviceIsLaidWhole(t *testing.T) {
	boot := filepath.Join(t.TempDir(), "board_bootloader-0.11.0_s140_7.3.0.hex")
	if err := os.WriteFile(boot, []byte(":020000001122CB\n:041000005566778832\n"+
		":02000004000FEB\n:04400000AABBCCDDAE\n:00000001FF\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := &EmulatedNode{Image: writeUF2(t, 0x27000), BoardBootloader: boot}
	plan, err := e.flashRegions()
	if err != nil {
		t.Fatalf("a bootloader carrying its SoftDevice still asked for Nordic's: %v", err)
	}
	var at []uint32
	for _, p := range plan.parts {
		at = append(at, p.addr)
	}
	want := []uint32{0, 0x1000, 0xF4000, 0x27000, nrf52BootSettings}
	if fmt.Sprint(at) != fmt.Sprint(want) {
		t.Fatalf("regions at %X, want %X", at, want)
	}
	if plan.parts[1].data[0] != 0x55 {
		t.Error("the SoftDevice laid is not the bootloader file's own")
	}
}

// What a bootloader committed is read back from the kept flash at the base its
// build was linked at, and only while the settings page says it is valid.
func TestTheKeptApplicationIsWhatTheBootloaderCommitted(t *testing.T) {
	dir := t.TempDir()
	flash := make([]byte, nrf52FlashBytes)
	app := make([]byte, 0x1000)
	copy(app, []byte{0x00, 0x00, 0x04, 0x20, 0x01, 0x61, 0x02, 0x00})
	copy(flash[0x26000:], app)
	copy(flash[nrf52BootSettings:], appValid(uint32(len(app))).data)
	path := filepath.Join(dir, "flash-000000000000.bin")
	if err := os.WriteFile(path, flash, 0o644); err != nil {
		t.Fatal(err)
	}
	base, got, ok := KeptApplication(dir)
	if !ok || base != 0x26000 || !bytes.Equal(got, app) {
		t.Fatalf("read back 0x%X, %d bytes, ok %v", base, len(got), ok)
	}
	flash[nrf52BootSettings] = 0xFF
	if err := os.WriteFile(path, flash, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := KeptApplication(dir); ok {
		t.Fatal("an application the bootloader marked invalid was kept")
	}
}

// A bootloader names the SoftDevice it runs on in its file name, and a blank
// board needs that one under it.
func TestABootloaderNamesItsSoftDevice(t *testing.T) {
	for name, want := range map[string]string{
		"wiscore_rak4631_board_bootloader-0.4.4_s140_6.1.1.hex": "6.1.1",
		"some_board_bootloader-0.9.0_s140_7.3.0.hex":            "7.x",
		"plain.hex": "",
	} {
		if got := bootloaderSoftDevice(name); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}
