package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// A part whose old storage could not be cleared is not left on the bench, so
// sending the same drawing again puts all of it there.
func TestADrawingRefusedPartWayCanBeSentAgain(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs a folder that refuses a delete")
	}
	bb, _ := testBoard(t)
	held := filepath.Join(firmware.NodeWorkDir(inward("RetryB")), "held")
	if err := os.MkdirAll(held, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(held, "f"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	free := func() { _ = os.Chmod(held, 0o755) }
	t.Cleanup(func() { free(); _ = os.RemoveAll(filepath.Dir(held)) })
	if err := os.Chmod(held, 0o555); err != nil {
		t.Fatal(err)
	}
	parts := []BoardNode{{Name: "RetryA", Kind: "r"}, {Name: "RetryB", Kind: "r"}, {Name: "RetryC", Kind: "r"}}
	if r := bb.Sync(parts, nil); r.OK {
		t.Fatal("a part that could not be cleared was taken")
	}
	free()
	if r := bb.Sync(parts, nil); !r.OK {
		t.Fatal(r.Said)
	}
	if n := len(bb.cur().st.Snapshot().Nodes); n != 3 {
		t.Errorf("%d parts after sending it again, want 3", n)
	}
	if _, err := os.Stat(held); !os.IsNotExist(err) {
		t.Error("the part kept its old storage")
	}
}
