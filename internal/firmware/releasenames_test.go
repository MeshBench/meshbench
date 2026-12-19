package firmware

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestReleaseAliases(t *testing.T) {
	for _, c := range []struct {
		role, version string
		want          []string
	}{
		{"simple_repeater", "v1.9.0", []string{"v1.9.0", "repeater-v1.9.0"}},
		{"simple_repeater", "repeater-v1.9.0", []string{"repeater-v1.9.0", "v1.9.0"}},
		{"companion_radio_usb", "v1.19.0", []string{"v1.19.0", "companion-v1.19.0"}},
		{"simple_room_server", "room-server-v1.17.1", []string{"room-server-v1.17.1", "v1.17.1"}},
		{"simple_repeater", "main", []string{"main"}},
		{"simple_repeater", "mc-dev", []string{"mc-dev"}},
	} {
		if got := ReleaseAliases(c.role, c.version); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %s: %q, want %q", c.role, c.version, got, c.want)
		}
	}
}

// A native build asked for by its bare release is named as it is filed.
func TestOnDiskNamesTheBuildAsItIsFiled(t *testing.T) {
	dir := t.TempDir()
	c := &NativeCatalogue{CacheDir: dir}
	p := filepath.Join(dir, "native", "repeater-v1.17.1", fmt.Sprintf("meshcore-simple_repeater-%s-%s", runtime.GOOS, runtime.GOARCH))
	if runtime.GOOS == "windows" {
		p += ".exe"
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := recordChecksum(p, []byte("binary")); err != nil {
		t.Fatal(err)
	}
	if got := c.OnDisk("simple_repeater", "v1.17.1"); got != "repeater-v1.17.1" {
		t.Fatalf("v1.17.1 is filed as %q", got)
	}
	if got := c.OnDisk("simple_repeater", "dev"); got != "dev" {
		t.Fatalf("dev became %q", got)
	}
}
