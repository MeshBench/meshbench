package session

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/antenna"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A build change made while the whole mesh is starting used to stop the node,
// be refused its start, and leave it "off: stopped, or out of power". It now
// waits for the start under way and comes back up.
func TestLiveBuildChangeWaitsForAStartUnderWay(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	version := "companion-v1.19.0"
	if _, err := os.Stat(os.ExpandEnv("$HOME/.cache/meshbench/firmware/native/" + version)); err != nil {
		t.Skip("needs the native build " + version)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	n := scenario.Node{
		Name: "Phone", Kind: scenario.Companion,
		Position: scenario.LatLon{Lat: 56.7, Lon: -3.9}, HeightAGLm: 2,
		Antenna:    antenna.Mounted{Pattern: antenna.Dipole{}, Polarisation: "vertical"},
		TxPowerDBm: 14, NoiseFigureDB: 6,
		Radio: scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62500, SpreadFactor: 8, CodingRate: 4},
	}
	st := state.New(10)
	s := &Sim{gpuAsked: true}
	Register(st, s)
	go st.Run(ctx)
	s.build([]scenario.Node{n}, 869.618)
	if err := s.eng.AttachNative(ctx, 4417); err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	s.starting.Store(true) // as if Play were still bringing the mesh up
	if _, err := st.Do(ctx, "node.set_firmware", map[string]any{"node": "Phone", "version": version}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	s.starting.Store(false)

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		ran := false
		for _, l := range st.Snapshot().Log {
			ran = ran || l == "Phone now runs "+version
		}
		if en, ok := s.eng.NodeByName("Phone"); ran && ok && s.eng.FirmwareOf(en) != nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("the node did not come back after the start under way finished: %q", st.Snapshot().Log)
}
