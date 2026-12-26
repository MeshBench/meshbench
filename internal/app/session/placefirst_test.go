package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// The first repeater on an empty map had nobody to copy a build from, and Play
// refused the network for it.
func TestTheFirstNodeOfItsKindGetsABuildToRun(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	dir := filepath.Join(firmware.DefaultCacheDir(), "native", "repeater-v1.17.1")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, firmware.NativeBinaryName("simple_repeater")), []byte("#!/bin/true\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	mine := []scenario.Node{repeaterNode("First")}
	mine[0].Firmware = scenario.FirmwareRef{}
	pinFirst(mine)
	if got := mine[0].Firmware.Version; got != "repeater-v1.17.1" {
		t.Errorf("the first repeater runs %q, not the build that is here", got)
	}
}
