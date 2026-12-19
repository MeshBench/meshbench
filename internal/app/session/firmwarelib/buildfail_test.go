package firmwarelib

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// A build that does not compile leaves its job marked failed, and its last
// lines and log where a window or a script can read them.
func TestAFailedBuildKeepsItsJobAndItsOutput(t *testing.T) {
	native, src := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(native, "build.sh"), []byte(
		"#!/bin/bash\necho compiling $1\necho 'src/helpers/x.cpp:12: error: POWER_RESETREAS_DOG_Msk was not declared' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(src, "examples", "simple_repeater"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MESHCORE_NATIVE", native)
	t.Setenv("MESHCORE_CRYPTO", t.TempDir())
	t.Setenv("MESHCORE_RADIOLIB", t.TempDir())

	store := state.New(10)
	sim := &session.Sim{}
	session.Register(store, sim)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	go store.Run(ctx)
	if _, err := store.Do(ctx, "firmware.build", map[string]any{"source": src, "role": "simple_repeater"}); err != nil {
		t.Fatal(err)
	}
	for ctx.Err() == nil {
		r, _ := store.Do(ctx, "firmware.build_result", nil)
		m, _ := r.(map[string]any)
		if m["ok"] == false && m["source"] == src {
			tail, _ := m["tail"].([]string)
			if !strings.Contains(strings.Join(tail, "\n"), "POWER_RESETREAS_DOG_Msk") {
				t.Fatalf("the compiler's error is not in the tail: %q", tail)
			}
			if p, _ := m["log"].(string); p == "" {
				t.Fatal("no log file")
			} else if b, _ := os.ReadFile(p); !strings.Contains(string(b), "compiling simple_repeater") {
				t.Fatalf("the log does not hold the output: %q", b)
			}
			for _, j := range store.Snapshot().Jobs {
				if j.ID == "firmware-build" && j.Failed && j.Finished {
					return
				}
			}
			t.Fatalf("no failed job row: %+v", store.Snapshot().Jobs)
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the build never reported")
}
