package emulated

import (
	"os"
	"path/filepath"
	"testing"
)

// A download leaves the chip model in the folder it unpacks to, and Windows
// allows no link out of it, so it has to be found there.
func TestADownloadedChipModelIsFoundInItsOwnFolder(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "virtual-sx1262-windows-amd64", "lib")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(lib, "libvirtualsx1262.dll")
	if err := os.WriteFile(want, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, ok := findIn(dir, []string{"libvirtualsx1262.dll"}); !ok || got != want {
		t.Fatalf("found %q, want %q", got, want)
	}
}
