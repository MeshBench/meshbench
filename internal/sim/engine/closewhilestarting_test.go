package engine

import (
	"errors"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/fakenative"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Changing a bench replaces its network, and a node the old one was still
// starting kept its storage until that start ran its course. The new network's
// start of the same node was then refused as "already running in another
// MeshBench window", and Play gave up.
func TestClosingANetworkLetsGoOfANodeStillStarting(t *testing.T) {
	t.Setenv(fakenative.EnvMode, fakenative.ModeStuck)
	t.Setenv(firmware.EnvNativeBinary, fakenative.Path())
	t.Setenv(firmware.EnvNodeFS, t.TempDir())
	e := New(nil, Config{})
	n := scenario.Node{Name: "Hub", Kind: scenario.SimpleRepeater}
	n.Firmware.Version = "v1"
	e.Add(n, nil)

	said := make(chan error, 1)
	go func() { said <- e.AttachOne(t.Context(), 1, "Hub") }()
	time.Sleep(300 * time.Millisecond) // long enough to be waiting on the child
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-said:
		if !errors.Is(err, ErrClosedDuringAttach) {
			t.Errorf("a start on a closed network said %v", err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("the start carried on after its network closed")
	}
	lock, err := firmware.LockWorkDir(firmware.NodeWorkDir("Hub"))
	if err != nil {
		t.Fatalf("the node's storage is still held: %v", err)
	}
	_ = lock.Release()
}
