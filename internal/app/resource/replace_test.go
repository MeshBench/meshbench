package resource

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// installed is a folder with an old tool in it and a new one unpacked beside.
func installed(t *testing.T) (dir, next, root string) {
	t.Helper()
	dir = t.TempDir()
	next, root = filepath.Join(dir, ".unpacking-1", "renode"), filepath.Join(dir, "renode")
	for path, text := range map[string]string{
		filepath.Join(next, "renode.exe"): "new",
		filepath.Join(root, "renode.exe"): "old", filepath.Join(root, "Accessibility.dll"): "old",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir, next, root
}

func TestAReplacedToolLeavesNothingBehind(t *testing.T) {
	dir, next, root := installed(t)
	if err := replaceFolder("renode", next, root); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "renode.exe")); string(b) != "new" {
		t.Errorf("the tool in place is %q", b)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".replaced-*")); len(left) > 0 {
		t.Errorf("the old copy is still here: %v", left)
	}
}

// A board running from the tool keeps the whole of it, and the reason names
// the tool and the way out rather than a file and a system error.
func TestAToolInUseIsLeftWhole(t *testing.T) {
	refusal := error(os.ErrPermission)
	if runtime.GOOS == "windows" {
		refusal = syscall.Errno(32)
	}
	was := moveFolder
	t.Cleanup(func() { moveFolder = was })
	moveFolder = func(from, to string, _ time.Duration) error {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: refusal}
	}
	for what, act := range map[string]func(next, root string) error{
		"replacing": func(next, root string) error { return replaceFolder("renode", next, root) },
		"removing":  func(_, root string) error { return removeFolder("renode", root) },
	} {
		dir, next, root := installed(t)
		err := act(next, root)
		if !errors.Is(err, errToolInUse) {
			t.Fatalf("%s answered %v", what, err)
		}
		if !strings.Contains(err.Error(), "stop the boards") || strings.Contains(err.Error(), dir) {
			t.Errorf("%s says %q", what, err)
		}
		if _, err := os.Stat(filepath.Join(root, "Accessibility.dll")); err != nil {
			t.Errorf("%s took a file out of a tool in use: %v", what, err)
		}
		if left, _ := filepath.Glob(filepath.Join(dir, ".replaced-*")); len(left) > 0 {
			t.Errorf("%s left %v", what, left)
		}
	}
}
