package emulated

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAHalfUnpackedRenodeIsNotInstalled(t *testing.T) {
	put := func(p string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "renode_1.16.1-portable")
	put(filepath.Join(in, "renode"))
	if p, ok := findIn(dir, []string{"renode"}); ok {
		t.Fatalf("%s counts as installed with no chip descriptions beside it", p)
	}
	put(filepath.Join(in, "platforms", "cpus", "nrf52840.repl"))
	if _, ok := findIn(dir, []string{"renode"}); !ok {
		t.Fatal("a whole one is not found")
	}
	own := t.TempDir()
	put(filepath.Join(own, "renode"))
	if _, ok := findIn(own, []string{"renode"}); !ok {
		t.Fatal("a Renode somebody put there themselves is not found")
	}
}
