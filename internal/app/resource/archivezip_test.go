package resource

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware/unpack"
)

type zipped struct {
	name, body string
	link       bool
}

func zipOf(t *testing.T, entries ...zipped) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		h.SetMode(0o644)
		if e.link {
			h.SetMode(os.ModeSymlink | 0o777)
		}
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func zippedTool(body []byte) toolRelease {
	return toolRelease{Name: "renode", Version: "test", Why: "w", Terms: "t",
		Assets: map[string]toolAsset{platform(): {URL: "https://example.invalid/r.zip",
			SHA256: digest(body), Bytes: int64(len(body)), Kind: zipArchive, Magic: elfAMD64,
			Root: "renode_1-portable", Binary: "renode_1-portable/renode"}}}
}

// Renode's Windows package holds a link to a folder that comes after it in the
// archive. What it points at has to be readable through it on every system,
// with no more rights than an ordinary account has.
func TestAZipsLinkedFolderCanBeReadThroughTheLink(t *testing.T) {
	src := filepath.Join(t.TempDir(), "r.zip")
	body := zipOf(t, zipped{"r/plugins/a/lib/shared", "../../b/libs/shared", true},
		zipped{"r/plugins/b/libs/shared/x.cpp", "code", false})
	if err := os.WriteFile(src, body, 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := unpack.Archive(src, dir, unpack.Zip, nil); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "r", "plugins", "a", "lib", "shared", "x.cpp"))
	if err != nil || string(got) != "code" {
		t.Errorf("read %q through the link: %v", got, err)
	}
}

// A download that will not unpack leaves nothing a lookup would run, and the
// copy that was there before stays.
func TestAFailedUnpackLeavesNoHalfInstalledTool(t *testing.T) {
	dir := t.TempDir()
	body := zipOf(t, zipped{"renode_1-portable/renode", "program", false},
		zipped{"renode_1-portable/out", "../../../../etc", true})
	_, err := fetchOne(t, dir, zippedTool(body), body)
	if err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("a link out of the tools directory was accepted: %v", err)
	}
	left, _ := os.ReadDir(dir)
	for _, e := range left {
		t.Errorf("%s was left behind", e.Name())
	}
	old := filepath.Join(dir, "renode_1-portable", "renode")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("working"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := fetchOne(t, dir, zippedTool(body), body); err == nil {
		t.Fatal("accepted the second time")
	}
	if got, _ := os.ReadFile(old); string(got) != "working" {
		t.Error("the working copy was lost to a download that failed")
	}
}
