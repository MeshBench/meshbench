package firmware

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNewestOfficialTakesTheHighestReleasePerRole(t *testing.T) {
	img := func(role, version string) NativeImage {
		return NativeImage{Role: role, Version: version, OS: runtime.GOOS, Arch: runtime.GOARCH}
	}
	got := NewestOfficial([]NativeImage{
		img("simple_repeater", "repeater-v1.9.0"),
		img("simple_repeater", "repeater-v1.18.0"),
		img("simple_repeater", "repeater-v1.17.1"),
		img("simple_repeater", "main"),
		img("companion_radio", "companion-v1.17.1"),
		img("companion_radio", "dev"),
		{Role: "simple_room_server", Version: "room-server-v9.0.0", OS: "plan9", Arch: "mips"},
	})
	want := map[string]string{"simple_repeater": "repeater-v1.18.0", "companion_radio": "companion-v1.17.1"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q, want %q", k, got[k], v)
		}
	}
}

// A branch built here and called dev was passed over for the dev MeshCore
// publishes, or refused where that one had no such role. An import over a
// download was refused as damaged by the download's own digest.
func TestABuildOfOnesOwnIsRunWhateverItIsCalled(t *testing.T) {
	cache := t.TempDir()
	own := filepath.Join(t.TempDir(), "built")
	if err := os.WriteFile(own, []byte("mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	at := filepath.Join(cache, "native", "dev", NativeBinaryName("simple_repeater"))
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(at, []byte("published"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := recordChecksum(at, []byte("published")); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(cache, own, "dev", "simple_repeater", ""); err != nil {
		t.Fatal(err)
	}
	c := &NativeCatalogue{CacheDir: cache, HTTP: refuses{t}}
	got, err := c.Ensure(context.Background(), "simple_repeater", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(got); string(b) != "mine" {
		t.Errorf("runs %q", b)
	}
}

type refuses struct{ t *testing.T }

func (r refuses) Do(req *http.Request) (*http.Response, error) {
	r.t.Errorf("asked %s for a build that is already here", req.URL)
	return nil, os.ErrNotExist
}
