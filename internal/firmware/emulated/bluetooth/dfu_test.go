package bluetooth

import (
	"archive/zip"
	"encoding/binary"
	"os"
	"path/filepath"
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

// legacyInit is an adafruit-nrfutil init packet: device type and revision,
// application version, one SoftDevice requirement and the image's CRC.
var legacyInit = []byte{0x52, 0x00, 0x68, 0xCE, 0xFF, 0xFF, 0xFF, 0xFF, 0x01, 0x00, 0xFE, 0xFF, 0x2E, 0x7D}

// A package that replaces the SoftDevice and bootloader is sent first, with
// both sizes in its start packet, and the application after it.
func TestAPackageSendsWhatTheApplicationRunsOnFirst(t *testing.T) {
	path := writePackage(t, `{"manifest":{
		"application":{"bin_file":"app.bin","dat_file":"app.dat"},
		"softdevice_bootloader":{"bin_file":"sd_bl.bin","dat_file":"sd_bl.dat","sd_size":12,"bl_size":4}}}`,
		map[string][]byte{"app.bin": make([]byte, 8), "app.dat": legacyInit, "sd_bl.bin": make([]byte, 16), "sd_bl.dat": legacyInit})
	pkg, err := ReadDFUPackage(path)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Secure || len(pkg.Parts) != 2 || pkg.Parts[0].Type != dfuSoftDevice|dfuBootloader || pkg.Parts[1].Type != dfuApplication {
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

// A Secure DFU package says so, because only a secure bootloader takes it.
func TestASecureDFUPackageIsKnownForOne(t *testing.T) {
	path := writePackage(t, `{"manifest":{"bootloader":{"bin_file":"bl.bin","dat_file":"bl.dat"}}}`,
		map[string][]byte{"bl.bin": make([]byte, 16), "bl.dat": {0x12, 0x03, 0x0A, 0x01, 0x00}})
	pkg, err := ReadDFUPackage(path)
	if err != nil || !pkg.Secure || len(pkg.Parts) != 1 {
		t.Fatalf("pkg = %+v, err = %v", pkg, err)
	}
}

// A new bootloader arrives through the application's space, and the board was
// said to have started a new build when it had none.
func TestANewBootloaderLeavesNoApplication(t *testing.T) {
	both, boot, app := DFUPart{Type: dfuSoftDevice | dfuBootloader}, DFUPart{Type: dfuBootloader}, DFUPart{Type: dfuApplication}
	for name, c := range map[string]struct {
		pkg  DFUPackage
		none bool
	}{
		"a bootloader and SoftDevice": {DFUPackage{Parts: []DFUPart{both}}, true},
		"a bootloader":                {DFUPackage{Parts: []DFUPart{boot}}, true},
		"an application":              {DFUPackage{Parts: []DFUPart{app}}, false},
		"everything":                  {DFUPackage{Parts: []DFUPart{both, app}}, false},
		"a secure bootloader":         {DFUPackage{Parts: []DFUPart{boot}, Secure: true}, false},
		"a secure SoftDevice":         {DFUPackage{Parts: []DFUPart{both}, Secure: true}, true},
	} {
		if got := c.pkg.LeavesNoApplication(); got != c.none {
			t.Errorf("%s leaves no application: %v, want %v", name, got, c.none)
		}
	}
}
