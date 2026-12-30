package engine_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Real MeshCore firmware sets the private sync word, and each way of running it
// says so: MESHBENCH_LIVE=1, with the builds named below in the cache.
func TestFirmwareReportsItsSyncWord(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	for name, fw := range map[string]scenario.FirmwareRef{
		"native": {Role: "simple_repeater", Version: goldenFirmware},
		"renode": {Role: "simple_repeater", Version: "v1.19.0", Board: "RAK_4631"},
		"qemu":   {Role: "simple_repeater", Version: "v1.19.0", Board: "Heltec_v3"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := engine.New(flat{}, engine.Config{FreqMHz: 869.618, SF: 8,
				BandwidthHz: 62_500, CodingRate: 4, NoiseFigDB: 6, StepMs: 10, Seed: 4417})
			defer func() { _ = e.Close() }()
			n := node(name, 56.7, -3.9, 22)
			n.Radio = scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62_500,
				SpreadFactor: 8, CodingRate: 4}
			n.Firmware = fw
			e.Add(n, nil)
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			if err := e.AttachNative(ctx, 4417); err != nil {
				t.Skipf("not started: %v", err)
			}
			for at := uint32(500); ctx.Err() == nil; at += 500 {
				if err := e.Run(ctx, at); err != nil {
					t.Fatal(err)
				}
				st := e.Nodes()[0].Firmware.Bridge.Stats()
				if st.PreambleSyms == 32 && st.SF == 8 {
					if st.SyncWord != 0x1424 || st.InvertIQ {
						t.Fatalf("sync word %#04x, inverted %v; want 0x1424 and not", st.SyncWord, st.InvertIQ)
					}
					return
				}
				time.Sleep(50 * time.Millisecond)
			}
			t.Fatal("the radio was never set up")
		})
	}
}
