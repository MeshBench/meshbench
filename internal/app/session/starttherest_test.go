package session

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/fakenative"
)

// A node that will not start is reported, and the others are still told their
// names and regions.
func TestOneNodeThatWillNotStartLeavesTheRestTold(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("APPDATA", d)
	t.Setenv(fakenative.EnvMode, fakenative.ModeAttach)
	t.Setenv(firmware.EnvNativeBinary, fakenative.Path())
	t.Setenv(firmware.EnvNodeFS, t.TempDir())
	names := []string{"One", "Two"}
	st, ctx := bulkSession(t, names...)
	for _, n := range names {
		ask(t, st, ctx, "node.set_firmware_only", map[string]any{"node": n, "version": "stand-in"})
	}
	eventually(t, "the links", func() bool {
		return ask(t, st, ctx, "sim.state", nil)["links_measured"] == true
	})
	held, err := firmware.LockWorkDir(firmware.NodeWorkDir("Two"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.Release() }()

	ask(t, st, ctx, "sim.start", nil)
	eventually(t, "the start to be reported as failed", func() bool {
		why, _ := ask(t, st, ctx, "firmware.state", nil)["failed"].(string)
		return strings.Contains(why, "1 of 2")
	})
	if n := up(st, ctx); n != 1 {
		t.Fatalf("%d running, want 1", n)
	}
	if now := st.Snapshot().NowMs; now == 0 {
		t.Error("the node that started was never told what it is")
	}
}
