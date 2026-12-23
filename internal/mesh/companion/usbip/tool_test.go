package usbip

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// usbip-win2's installer adds nothing to PATH, so a computer with the driver
// was told it had none.
func TestTheWindowsDriverIsFoundWhereItsInstallerPutsIt(t *testing.T) {
	root := t.TempDir()
	env := func(name string) string {
		if name == "ProgramFiles" {
			return root
		}
		return ""
	}
	nowhere := func(string) (string, error) { return "", errors.New("not on PATH") }
	if path, ok := tool("windows", env, nowhere); ok {
		t.Errorf("found %s before anything was installed", path)
	}
	want := filepath.Join(root, "USBip", "usbip.exe")
	if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(want, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if path, ok := tool("windows", env, nowhere); !ok || path != want {
		t.Errorf("got %q, %v", path, ok)
	}
	if _, ok := tool("linux", env, nowhere); ok {
		t.Error("a Linux computer was offered a Windows program")
	}
}
