package emulated

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A build inside a checkout finds the checkout's own tools/renode.
func TestCheckoutSupportIsFoundFromABinaryInsideTheTree(t *testing.T) {
	root := t.TempDir()
	periph := filepath.Join(root, "tools", "renode", "peripherals")
	if err := os.MkdirAll(periph, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(periph, "VirtualSX1262.cs"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "cmd", "meshbench3", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, want := checkoutSupport(bin), filepath.Join(root, "tools", "renode"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := checkoutSupport(t.TempDir()); got != "" {
		t.Fatalf("outside a checkout: %q", got)
	}
}

// Missing files are said, with where they were looked for.
func TestMissingSupportSaysWhere(t *testing.T) {
	t.Setenv(EnvRenodeSupport, t.TempDir())
	if why := SupportMissing(); !strings.Contains(why, "not in") || !strings.Contains(why, EnvRenodeSupport) {
		t.Fatalf("said %q", why)
	}
	t.Setenv(EnvRenodeSupport, "../../../tools/renode")
	if why := SupportMissing(); why != "" {
		t.Fatalf("the checkout's own files were refused: %s", why)
	}
}
