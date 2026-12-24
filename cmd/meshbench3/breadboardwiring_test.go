package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// A saved board carries a node's own wiring, so putting it on the bench has
// to give the session that wiring as well as the build; and a build this
// computer does not hold must not cost the board the rest of its parts.
func TestABoardGivesItsNodesTheirOwnLinuxWiring(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("HOME", home)
	name := "meshcore-simple_repeater-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	img := filepath.Join(firmware.DefaultCacheDir(), "native", "mine", name)
	if err := os.MkdirAll(filepath.Dir(img), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(img, []byte("not a program"), 0o755); err != nil {
		t.Fatal(err)
	}
	stock := firmware.LinuxPresets[0].Launch
	if err := firmware.SaveBuildSettings(img, firmware.BuildSettings{Linux: &stock}); err != nil {
		t.Fatal(err)
	}
	bb, _ := testBoard(t)
	own := stock
	own.Args = "--mine {name}"
	held := func(node string) any {
		t.Helper()
		r := bb.call("node.linux", map[string]any{"node": inward(node)})
		if !r.OK {
			t.Fatal(r.Said)
		}
		l, _ := r.Value.(map[string]any)["own"].(*firmware.LinuxLaunch)
		if l == nil {
			return nil
		}
		return l.Args
	}
	parts := []BoardNode{
		{Name: "A", Kind: "r", Build: "mine", Linux: &own},
		{Name: "B", Kind: "r", Build: "not-here", Linux: &own},
		{Name: "C", Kind: "r", Build: "mine"},
	}
	if r := bb.Sync(parts, nil); !r.OK {
		t.Fatal(r.Said)
	}
	if got := held("A"); got != own.Args {
		t.Errorf("A holds %v, want its own wiring", got)
	}
	if got := held("C"); got != nil {
		t.Errorf("C was given %v and has no wiring of its own", got)
	}
	parts[0].Linux = nil
	if r := bb.Sync(parts, nil); !r.OK {
		t.Fatal(r.Said)
	}
	if got := held("A"); got != nil {
		t.Errorf("A still holds %v after it was taken off", got)
	}
}
