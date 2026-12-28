package firmware

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRadioLibPin(t *testing.T) {
	for name, c := range map[string]struct{ ini, want string }{
		"registry version": {"lib_deps =\n  jgromes/RadioLib @ 7.8.1\n", "7.8.1"},
		"caret version":    {"lib_deps =\n  jgromes/RadioLib @ ^7.7.1\n", "7.7.1"},
		"git commit, the registry pin commented out": {
			"lib_deps =\n  ;jgromes/RadioLib @ ^7.7.1\n  https://github.com/jgromes/RadioLib.git#6d8934836678d8894e3d556550475b37dce3e2b6\n",
			"6d8934836678d8894e3d556550475b37dce3e2b6"},
		"nothing":       {"lib_deps =\n  rweather/Crypto @ ^0.4.0\n", ""},
		"only comments": {"; jgromes/RadioLib @ 7.8.1\n# jgromes/RadioLib @ 7.9.0\n", ""},
	} {
		if got := RadioLibPin(strings.NewReader(c.ini)); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// No platformio.ini is no pin, and the vendored copy is used; one that is
// there but cannot be read is an error, not a silent fall back.
func TestFindRadioLibTellsAbsentFromUnreadable(t *testing.T) {
	t.Setenv("MESHCORE_RADIOLIB", "")
	empty := t.TempDir()
	if got, err := FindRadioLib(context.Background(), empty, nil); err != nil || got != "" {
		t.Errorf("no platformio.ini: got %q, %v; want the vendored copy", got, err)
	}
	if os.Getuid() == 0 {
		t.Skip("root reads a file whatever its mode")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "platformio.ini"), nil, 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(filepath.Join(dir, "platformio.ini")); err == nil {
		t.Skip("Windows reads a file whatever its mode")
	}
	if _, err := FindRadioLib(context.Background(), dir, nil); err == nil {
		t.Error("an unreadable platformio.ini fell back to the vendored copy")
	}
}
