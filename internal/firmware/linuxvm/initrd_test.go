package linuxvm

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// An image fetched by an earlier MeshBench went on booting that one's agent,
// so a fix to the agent reached nobody who already had the image.
func TestTheMachineBootsThisBuildsAgent(t *testing.T) {
	dir := t.TempDir()
	kept := filepath.Join(dir, "initramfs.gz")
	var b bytes.Buffer
	g := gzip.NewWriter(&b)
	if err := WriteCPIO(g, map[string]CPIOEntry{"/init": {Data: []byte("the old agent"), Mode: 0o755}}); err != nil {
		t.Fatal(err)
	}
	_ = g.Close()
	if err := os.WriteFile(kept, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	first, err := overlaid(dir, kept, []byte("a new agent"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := overlaid(dir, kept, []byte("a newer agent"))
	if err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "booted-*")); len(left) != 1 || first == second {
		t.Errorf("kept %v after the agent changed", left)
	}
	f, err := os.Open(second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	all, err := io.ReadAll(z)
	if err != nil {
		t.Fatal(err)
	}
	was, now := bytes.Index(all, []byte("the old agent")), bytes.Index(all, []byte("a newer agent"))
	if was < 0 || now < was {
		t.Errorf("the new agent is at %d and the image's at %d: the later one wins", now, was)
	}
}
