package native_test

import (
	"sync/atomic"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/fakenative"
	"github.com/MeshBench/meshbench/internal/firmware/native"
)

type closingLog struct {
	syncBuf
	closed atomic.Bool
}

func (c *closingLog) Close() error { c.closed.Store(true); return nil }

// A node's log is a file in its own storage. Left open after the node stopped,
// Windows refused to delete it, so the next bench with a node of that name
// could not clear its storage and was left with one of its parts.
func TestTheLogIsClosedOnceTheNodeHasStopped(t *testing.T) {
	t.Setenv(fakenative.EnvMode, fakenative.ModeAttach)
	br, err := firmware.Listen("127.0.0.1:0", "fake-node")
	if err != nil {
		t.Fatal(err)
	}
	log := &closingLog{}
	n := &native.Native{Path: fakenative.Path(), Log: log}
	if err := n.Start(t.Context(), br.Addr()); err != nil {
		t.Fatal(err)
	}
	waitBridgeAttached(t, br)
	if log.closed.Load() {
		t.Fatal("closed while the node runs")
	}
	_ = br.Close()
	if err := n.Stop(); err != nil {
		t.Fatal(err)
	}
	if !log.closed.Load() {
		t.Error("the log is still open after the node has stopped")
	}
}
