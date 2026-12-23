package emulated

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInspectFileReadsUF2AboveSoftDevice(t *testing.T) {
	p := filepath.Join(t.TempDir(), "app.uf2")
	if err := WriteUF2(p, 0x27000, make([]byte, 3000)); err != nil {
		t.Fatal(err)
	}
	f := InspectFile(p)
	if f.Format != "uf2" || f.Chip != "nRF52840" || f.Base != 0x27000 {
		t.Fatalf("got %+v", f)
	}
	if why := f.WhyNotOn("nRF52840"); why != "" {
		t.Fatalf("refused on its own chip: %s", why)
	}
	if why := f.WhyNotOn("ESP32-S3"); !strings.Contains(why, "nRF52840") {
		t.Fatalf("an nRF image was not refused on an ESP32-S3 by name: %q", why)
	}
}

func TestIntelHexBecomesTheSameUF2(t *testing.T) {
	// Two data records at 0x00027000 through an extended linear address.
	hexText := ":020000040002F8\n:04700000AABBCCDD7E\n:04700400010203047E\n:00000001FF\n"
	dir := t.TempDir()
	src := filepath.Join(dir, "app.hex")
	if err := os.WriteFile(src, []byte(hexText), 0o600); err != nil {
		t.Fatal(err)
	}
	f := InspectFile(src)
	if f.Format != "hex" || f.Base != 0x27000 || f.Image != 8 || !f.Converted() {
		t.Fatalf("got %+v", f)
	}
	dst := filepath.Join(dir, "app.uf2")
	if err := WriteBoardUF2(src, dst); err != nil {
		t.Fatal(err)
	}
	r, err := SplitUF2(dst)
	if err != nil {
		t.Fatal(err)
	}
	if r[0].Addr != 0x27000 || !bytes.HasPrefix(r[0].Data, []byte{0xAA, 0xBB, 0xCC, 0xDD, 1, 2, 3, 4}) {
		t.Fatalf("regions %x at %x", r[0].Data[:8], r[0].Addr)
	}
}

func TestIntelHexChecksumRefused(t *testing.T) {
	if _, err := ParseIntelHex([]byte(":04000000AABBCCDD00\n")); err == nil {
		t.Fatal("a record with a wrong checksum was read")
	}
}

func TestESPImageChipAndHalfImage(t *testing.T) {
	img := make([]byte, 0x9000)
	img[0], img[3] = 0xE9, 0x30 // 8 MB
	binary.LittleEndian.PutUint16(img[12:], 9)
	f := inspectBytes(img, ".bin")
	if f.Chip != "ESP32-S3" || f.Partitions {
		t.Fatalf("got %+v", f)
	}
	if why := f.WhyNotOn("ESP32-S3"); !strings.Contains(why, "partition table") {
		t.Fatalf("an application alone was not refused: %q", why)
	}
	img[partitionTableOffset], img[partitionTableOffset+1] = partitionMagic[0], partitionMagic[1]
	if why := inspectBytes(img, ".bin").WhyNotOn("ESP32-S3"); why != "" {
		t.Fatalf("a whole image was refused: %s", why)
	}
	if why := inspectBytes(img, ".bin").WhyNotOn("ESP32"); !strings.Contains(why, "ESP32-S3 image") {
		t.Fatalf("an S3 image on a classic ESP32 was not refused: %q", why)
	}
}

func TestHostProgramIsNotABoardImage(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f := InspectFile(exe)
	if !f.Host || f.OS != runtime.GOOS {
		t.Fatalf("the test binary read as %+v", f)
	}
	if f.WhyNotOn("nRF52840") == "" {
		t.Fatal("a host program was accepted for a board")
	}
}

func TestUpdatePackageSaysWhatItCarries(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("manifest.json")
	_, _ = w.Write([]byte(`{"manifest":{"softdevice_bootloader":{"bin_file":"sd_bl.bin"}}}`))
	_ = z.Close()
	f := inspectBytes(b.Bytes(), ".zip")
	if f.Format != "zip" || len(f.Package) != 1 || f.Package[0] != "softdevice and bootloader" {
		t.Fatalf("got %+v", f)
	}
	if !strings.Contains(f.WhyNotOn("nRF52840"), "Update over Bluetooth") {
		t.Fatal("an update package was not sent to Update over Bluetooth")
	}
}
