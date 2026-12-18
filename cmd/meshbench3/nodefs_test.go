package main

import (
	"os"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// TestMain gives the package's tests their own node storage, so a test that
// starts real firmware neither collides with a workbench already running the
// same fixture nor leaves its nodes' state behind for one.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "meshbench3-nodefs-")
	if err != nil {
		panic(err)
	}
	os.Setenv(firmware.EnvNodeFS, dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
