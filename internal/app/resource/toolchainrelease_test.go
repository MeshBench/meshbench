package resource

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A copy fetched by last year's MeshBench was listed as this year's release,
// so nobody updating was told their emulator had not come with it.
func TestAnOlderCopyOfAToolIsSaidToBeOne(t *testing.T) {
	dir := t.TempDir()
	body := fakeExec(elfAMD64, 5000)
	rel := toolRelease{Name: "a-tool", Version: "v1", Why: "w", Terms: "t",
		Assets: map[string]toolAsset{platform(): {
			URL: "https://example.invalid/a-tool", SHA256: digest(body),
			Bytes: int64(len(body)), Kind: plainFile, Magic: elfAMD64,
		}},
	}
	if _, err := fetchOne(t, dir, rel, body); err != nil {
		t.Fatal(err)
	}
	bundled := filepath.Join(t.TempDir(), "a-tool")
	at := func(version, found string) Row {
		rel.Version = version
		toolReleases = []toolRelease{rel}
		tc := &Toolchain{Dir: dir, Find: func(string) (string, error) { return found, nil }}
		if (len(tc.Outdated()) == 1) != tc.row(rel).Outdated {
			t.Error("the list of what is outdated and the row disagree")
		}
		return tc.row(rel)
	}
	mine := filepath.Join(dir, "a-tool")
	if r := at("v1", mine); r.Outdated || r.Installed != "v1" {
		t.Errorf("a copy just fetched reads as %+v", r)
	}
	if r := at("v2", mine); !r.Outdated || r.Installed != "v1" || r.State != OnDisk {
		t.Errorf("a v1 copy under a build that expects v2 reads as %+v", r)
	}
	if r := at("v2", bundled); r.Outdated {
		t.Error("the copy beside the binary is the one used, and the cache's was called outdated")
	}
	if err := os.Remove(filepath.Join(dir, "a-tool.release")); err != nil {
		t.Fatal(err)
	}
	if r := at("v1", mine); !r.Outdated || r.Installed != "" {
		t.Errorf("a copy from before releases were noted reads as %+v", r)
	}
	tc := &Toolchain{Dir: dir}
	if err := tc.Remove(context.Background(), Row{Name: "a-tool"}); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("removing it left %v", left)
	}
}
