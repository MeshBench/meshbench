package firmware_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// A build a node is running can be fetched again: the running one is left
// alone and the next start gets the new file.
func TestABuildThatIsRunningCanBeImportedAgain(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not replace a running program, and Import says so")
	}
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep to run")
	}
	cache := t.TempDir()
	got, err := firmware.Import(cache, sleep, "v1", "simple_repeater", "")
	if err != nil {
		t.Fatal(err)
	}
	run := exec.Command(got.Path, "30")
	if err := run.Start(); err != nil {
		t.Skip("the copy does not run here:", err)
	}
	defer func() { _ = run.Process.Kill(); _ = run.Wait() }()

	fresh := filepath.Join(t.TempDir(), "fresh")
	if err := os.WriteFile(fresh, []byte("newer"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := firmware.Import(cache, fresh, "v1", "simple_repeater", ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(got.Path); string(b) != "newer" {
		t.Fatalf("the library holds %d bytes of the old build", len(b))
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(got.Path), ".importing-*")); left != nil {
		t.Fatalf("left behind: %v", left)
	}
}
