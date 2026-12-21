package bluetooth

import (
	"archive/zip"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePackage(t *testing.T, manifest string, files map[string][]byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "update.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	files["manifest.json"] = []byte(manifest)
	for name, b := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// A package that replaces the SoftDevice and bootloader is sent first, with
// both sizes in its start packet, and the application after it.
func TestAPackageSendsWhatTheApplicationRunsOnFirst(t *testing.T) {
	path := writePackage(t, `{"manifest":{
		"application":{"bin_file":"app.bin","dat_file":"app.dat"},
		"softdevice_bootloader":{"bin_file":"sd_bl.bin","dat_file":"sd_bl.dat","sd_size":12,"bl_size":4}}}`,
		map[string][]byte{"app.bin": make([]byte, 8), "app.dat": {1}, "sd_bl.bin": make([]byte, 16), "sd_bl.dat": {2}})
	pkg, err := ReadDFUPackage(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Parts) != 2 || pkg.Parts[0].Type != dfuSoftDevice|dfuBootloader || pkg.Parts[1].Type != dfuApplication {
		t.Fatalf("parts = %+v", pkg.Parts)
	}
	if pkg.Size() != 24 {
		t.Fatalf("size = %d, want 24", pkg.Size())
	}
	sizes := pkg.Parts[0].sizes()
	if binary.LittleEndian.Uint32(sizes[0:]) != 12 || binary.LittleEndian.Uint32(sizes[4:]) != 4 || binary.LittleEndian.Uint32(sizes[8:]) != 0 {
		t.Fatalf("start packet sizes = % x", sizes)
	}
	if app := pkg.Parts[1].sizes(); binary.LittleEndian.Uint32(app[8:]) != 8 {
		t.Fatalf("application sizes = % x", app)
	}
}

// A Secure DFU package is for another bootloader's protocol, and is refused
// by name rather than sent and turned down part-way.
func TestASecureDFUPackageIsRefusedByName(t *testing.T) {
	path := writePackage(t, `{"manifest":{"softdevice_bootloader":{"bin_file":"sd_bl.bin","dat_file":"sd_bl.dat",
		"info_read_only_metadata":{"bl_size":4,"sd_size":12}}}}`,
		map[string][]byte{"sd_bl.bin": make([]byte, 16), "sd_bl.dat": {2}})
	if _, err := ReadDFUPackage(path); err == nil || !strings.Contains(err.Error(), "Secure DFU") {
		t.Fatalf("err = %v", err)
	}
}
