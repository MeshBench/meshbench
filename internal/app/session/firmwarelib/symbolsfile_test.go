package firmwarelib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A symbols file that is not there and one that is not an ELF are different
// mistakes, put right in different ways.
func TestAMissingSymbolsFileIsNotCalledTheWrongKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.elf")
	if err := checkSymbols(path); err == nil || !strings.Contains(err.Error(), "there is no file at") {
		t.Errorf("a missing file answered %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"nodes": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkSymbols(path); err == nil || !strings.Contains(err.Error(), "not an ELF file") {
		t.Errorf("a file of another kind answered %v", err)
	}
}
