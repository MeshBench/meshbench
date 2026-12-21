package engine

import (
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A node's own wiring wins over its build's, and only for a build that is a
// Linux program: it never turns a native build into one.
func TestANodesOwnLinuxWiringAppliesOnlyToALinuxBuild(t *testing.T) {
	dir := t.TempDir()
	native, linux := filepath.Join(dir, "native"), filepath.Join(dir, "linux")
	build := firmware.LinuxPresets[0].Launch
	if err := firmware.SaveBuildSettings(linux, firmware.BuildSettings{Linux: &build}); err != nil {
		t.Fatal(err)
	}
	own := build
	own.NSS = 7
	n := &scenario.Node{}
	if got := linuxLaunch(n, linux); got == nil || got.NSS != build.NSS {
		t.Errorf("a node with no wiring of its own starts with %+v, want the build's", got)
	}
	n.Firmware.Linux = &own
	if got := linuxLaunch(n, linux); got == nil || got.NSS != 7 {
		t.Errorf("a node with its own wiring starts with %+v, want its own", got)
	}
	if got := linuxLaunch(n, native); got != nil {
		t.Errorf("a native build was started as a Linux program: %+v", got)
	}
}
