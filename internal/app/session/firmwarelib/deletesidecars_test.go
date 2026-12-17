package firmwarelib

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// Deleting a downloaded build takes its digest with it. The verb had its own
// copy of the delete that left the digest, and the folder, behind.
func TestDeletingABuildLeavesNothingOfIt(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	dir := filepath.Join(firmware.DefaultCacheDir(), "native", "room-server-v1.18.0")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "meshcore-simple_room_server-linux-amd64")
	for _, f := range []string{bin, bin + ".sha256", firmware.SettingsPath(bin)} {
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	store := state.New(10)
	sim := &session.Sim{}
	register(store, sim)
	catalogueOf(sim).fetching = true
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go store.Run(ctx)
	if _, err := store.Do(ctx, "firmware.delete", map[string]any{"path": bin}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		left, _ := os.ReadDir(dir)
		t.Errorf("left behind: %v", left)
	}
}
