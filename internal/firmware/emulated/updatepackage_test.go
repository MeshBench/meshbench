package emulated

import (
	"archive/zip"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func updatePackage(t *testing.T, manifest string, reset uint32) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "app.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	app := make([]byte, 600)
	binary.LittleEndian.PutUint32(app, 0x20040000)
	binary.LittleEndian.PutUint32(app[4:], reset)
	for name, b := range map[string][]byte{"manifest.json": []byte(manifest), "app.bin": app} {
		w, _ := z.Create(name)
		_, _ = w.Write(b)
	}
	_ = z.Close()
	_ = f.Close()
	return p
}

// The application comes out at the address it was linked for, and a package
// with nothing a board could start from is refused.
func TestAnUpdatePackagesApplicationIsLaidWhereItStarts(t *testing.T) {
	const app = `{"manifest":{"application":{"bin_file":"app.bin","dat_file":"app.dat"}}}`
	out := filepath.Join(t.TempDir(), "app.uf2")
	if err := WriteUpdateApplication(updatePackage(t, app, 0x27101), out); err != nil {
		t.Fatal(err)
	}
	if base, err := UF2Base(out); err != nil || base != 0x27000 {
		t.Errorf("it starts at %#x, %v", base, err)
	}
	for why, p := range map[string]string{
		"no application":     updatePackage(t, `{"manifest":{"bootloader":{"bin_file":"app.bin"}}}`, 0x27101),
		"an unknown address": updatePackage(t, app, 0x1101),
		"a missing file":     updatePackage(t, `{"manifest":{"application":{"bin_file":"other.bin"}}}`, 0x27101),
	} {
		if WriteUpdateApplication(p, out) == nil {
			t.Errorf("a package with %s was taken", why)
		}
	}
}
