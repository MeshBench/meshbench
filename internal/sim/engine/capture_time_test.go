package engine_test

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// The file declares nanoseconds and the engine wrote microseconds, so a run
// of thirty seconds opened in Wireshark as twenty milliseconds long.
func TestACaptureIsStampedInTheRunsOwnSeconds(t *testing.T) {
	e := engine.New(flat{100}, engine.Config{StepMs: 10, Seed: 4417, RFMode: engine.RFCalculated})
	e.Add(wfNode("a", 0, 22), nil)
	e.Add(wfNode("b", 0.010, 22), nil)
	path := filepath.Join(t.TempDir(), "run.pcapng")
	if err := e.StartCapture(path); err != nil {
		t.Fatal(err)
	}
	if err := e.Run(context.Background(), 2000); err != nil {
		t.Fatal(err)
	}
	e.InjectFrame(0, []byte("sent two seconds in"))
	if err := e.Run(context.Background(), 7000); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.StopCapture(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for off := 0; off+28 <= len(b); {
		typ, n := binary.LittleEndian.Uint32(b[off:]), int(binary.LittleEndian.Uint32(b[off+4:]))
		if typ == 6 { // enhanced packet block
			ns := uint64(binary.LittleEndian.Uint32(b[off+12:]))<<32 | uint64(binary.LittleEndian.Uint32(b[off+16:]))
			if ns < 2_000_000_000 || ns > 4_000_000_000 {
				t.Fatalf("frame sent at about 2 s is stamped %.6f s", float64(ns)/1e9)
			}
			return
		}
		if n <= 0 {
			break
		}
		off += n
	}
	t.Fatal("no frame in the capture")
}
