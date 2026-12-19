package firmwarelib

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A pin on a running node says it has changed nothing yet, the node reports
// the build it is still running, and apply restarts it onto the pin.
func TestLivePinSaysWhatIsStillRunningAndApplyRestarts(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	const version = "companion-v1.19.0"
	if _, err := os.Stat(os.ExpandEnv("$HOME/.cache/meshbench/firmware/native/" + version)); err != nil {
		t.Skip("needs the native build " + version)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	store := state.New(10)
	sim := &session.Sim{}
	session.Register(store, sim)
	go store.Run(ctx)
	sim.BuildSeeded([]scenario.Node{{Name: "Phone", Kind: scenario.Companion,
		Position: scenario.LatLon{Lat: 56.7, Lon: -3.9}, TxPowerDBm: 14,
		Radio: scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62500, SpreadFactor: 8, CodingRate: 4}}}, 869.618, 1)
	if err := sim.Engine().AttachNative(ctx, 1); err != nil {
		t.Fatal(err)
	}
	defer sim.Close()

	r, err := store.Do(ctx, "firmware.set", map[string]any{"node": "Phone", "version": version})
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(map[string]any); m["running_unchanged"] != 1 || m["note"] == nil {
		t.Fatalf("the pin did not say the node is still on its old build: %v", m)
	}
	running := func() string {
		r, _ := store.Do(ctx, "nodes.stats", nil)
		for _, st := range store.Snapshot().Stats {
			if st.Name == "Phone" {
				return st.RunningFirmware
			}
		}
		_ = r
		return "?"
	}
	if got := running(); got == "" || got == "?" {
		t.Fatalf("the node did not report the build it is still running: %q", got)
	}
	r, err = store.Do(ctx, "firmware.set", map[string]any{"node": "Phone", "version": version, "apply": true})
	if err != nil {
		t.Fatal(err)
	}
	if m := r.(map[string]any); m["restarted"] != 1 {
		t.Fatalf("apply restarted %v nodes, want 1", m["restarted"])
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		en, _ := sim.Engine().NodeByName("Phone")
		if sw, up := sim.Engine().StartedWith(en); up && sw.Version == version && running() == "" {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("after apply the node still reports %q", running())
}
