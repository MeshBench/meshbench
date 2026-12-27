package emulated

import (
	"os"
	"path/filepath"
	"testing"
)

// The link a fetch leaves has no extension, and Windows cannot start a program
// by that name, so what is answered is the program the link leads to.
func TestAToolFoundThroughItsLinkIsTheProgramItself(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(dir, "qemu-x86_64", "qemu", "bin", "qemu-system-x86_64.exe")
	if err := os.MkdirAll(filepath.Dir(inner), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inner, []byte("MZ"), 0o755); err != nil { //nolint:gosec // stands in for a program
		t.Fatal(err)
	}
	if err := os.Symlink(inner, filepath.Join(dir, "qemu-system-x86_64")); err != nil {
		t.Skip("this machine makes no links:", err)
	}
	got, ok := findIn(dir, []string{"qemu-system-x86_64", "qemu-system-x86_64.exe"})
	if !ok || got != inner {
		t.Errorf("found %q, want %q", got, inner)
	}
}
