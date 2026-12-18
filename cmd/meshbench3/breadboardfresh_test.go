package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// A part placed on a bench boots with nothing a board of the same name on an
// earlier bench left in node storage.
func TestAPartPlacedOnABenchStartsFresh(t *testing.T) {
	bb, _ := testBoard(t)
	dir := firmware.NodeWorkDir(inward("Fresh"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dir, "contacts3")
	if err := os.WriteFile(old, []byte("from another bench"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := bb.Sync([]BoardNode{{Name: "Fresh", Kind: "c"}}, nil); !r.OK {
		t.Fatal(r.Said)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("the new bench's part still holds %s (err %v)", old, err)
	}
}
