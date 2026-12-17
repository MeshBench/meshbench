package firmware

import (
	"os"
	"path/filepath"
	"testing"
)

// A native build with settings beside it is still one build, the binary.
func TestANativeBuildsSettingsFileIsNotABuild(t *testing.T) {
	dir := t.TempDir()
	v := filepath.Join(dir, "native", "repeater-v1.18.0")
	if err := os.MkdirAll(v, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(v, "meshcore-simple_repeater-linux-amd64")
	for name, body := range map[string]string{bin: "binary-bytes", SettingsPath(bin): `{"notes":"x"}`, bin + ".sha256": "ab"} {
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := ListInstalled(dir)
	if len(got) != 1 || got[0].Path != bin {
		t.Fatalf("listed %+v, want only the binary", got)
	}
}
