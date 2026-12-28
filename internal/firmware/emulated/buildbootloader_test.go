package emulated

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// bootloaderPackage is an update package with a SoftDevice 7.3.0 and a
// bootloader in it, of sizes no real one has.
func bootloaderPackage(t *testing.T, claims int) string {
	t.Helper()
	sd := bytes.Repeat([]byte{0x5D}, 0x26000)
	at := func(a uint32) []byte { return sd[a-nrf52MBREnd:] }
	binary.LittleEndian.PutUint32(at(sdMagicAddr), sdInfoMagic)
	binary.LittleEndian.PutUint32(at(sdSizeAddr), 0x27000)
	binary.LittleEndian.PutUint16(at(sdFWIDAddr), 0x0123)
	boot := append(bytes.Repeat([]byte{0xB0}, 0x1005), secureDFUBase...)
	p := filepath.Join(t.TempDir(), "fleet.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	manifest := fmt.Sprintf(`{"manifest":{"softdevice_bootloader":{"bin_file":"sd_bl.bin","sd_size":%d,"bl_size":%d}}}`, claims, len(boot))
	for name, b := range map[string][]byte{"manifest.json": []byte(manifest), "sd_bl.bin": append(sd, boot...)} {
		w, _ := z.Create(name)
		_, _ = w.Write(b)
	}
	_ = z.Close()
	_ = f.Close()
	return p
}

// A build that brings its bootloader starts behind it, not behind the maker's,
// and a board that last held its maker's is given it.
func TestABuildStartsBehindTheBootloaderItBrings(t *testing.T) {
	dir := t.TempDir()
	hex, err := WriteBuildBootloader(bootloaderPackage(t, 0x26000), dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := "fleet_s140_7.3.0.hex"; filepath.Base(hex) != want {
		t.Errorf("filed as %s, want %s", filepath.Base(hex), want)
	}
	image := filepath.Join(dir, "app.uf2")
	if err := WriteUF2(image, 0x27000, []byte("application")); err != nil {
		t.Fatal(err)
	}
	e := &EmulatedNode{Emulator: Renode, Image: image, Dir: dir, BoardBootloader: hex, BuildBootloader: true}
	held := e.BootloaderHeld()
	if held.From != "build" || !held.Fits || held.SoftDevice != "s140 7.3.0" || held.Protocol != DFUSecure {
		t.Errorf("the board holds %+v", held)
	}

	maker := e.beneathFlash()
	for i := nrf52BootloaderBase; i < nrf52MBRParams; i++ {
		maker[i] = 0xAD
	}
	if e.boardServes(maker, 0x27000) {
		t.Error("a board holding its maker's bootloader was taken to serve the build")
	}
	if !e.boardServes(e.beneathFlash(), 0x27000) {
		t.Error("a board already holding the build's bootloader was not kept")
	}

	if _, err := e.underApplication("7.x"); err == nil {
		t.Error("laid flash with no MBR to start from")
	}
	if _, err := WriteBuildBootloader(bootloaderPackage(t, 0x25000), dir); err == nil {
		t.Error("a package that is not the size it says was taken")
	}
}
