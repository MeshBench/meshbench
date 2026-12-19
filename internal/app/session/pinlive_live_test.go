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

// Changing a link on a running bench used to rebuild the engine and restart
// every node, losing what had been typed at them. The processes now stay.
func TestLiveLinkChangeKeepsFirmwareRunning(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	radio := scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62500, SpreadFactor: 8, CodingRate: 4}
	mk := func(name string, lon float64) scenario.Node {
		return scenario.Node{Name: name, Kind: scenario.Companion,
			Position: scenario.LatLon{Lat: 56.7, Lon: lon}, HeightAGLm: 2,
			Antenna:    antenna.Mounted{Pattern: antenna.Dipole{}, Polarisation: "vertical"},
			TxPowerDBm: 14, NoiseFigureDB: 6, Radio: radio}
	}
	st := state.New(10)
	s := &Sim{gpuAsked: true}
	Register(st, s)
	go st.Run(ctx)
	s.build([]scenario.Node{mk("A", -3.900), mk("B", -3.901)}, 869.618)
	if err := s.eng.AttachNative(ctx, 4417); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	eng := s.eng
	na, _ := eng.NodeByName("A")
	before := eng.FirmwareOf(na)

	if _, err := st.Do(ctx, "link.pin", map[string]any{"a": "A", "b": "B", "loss_db": 130.0}); err != nil {
		t.Fatal(err)
	}
	if s.liveEngine() != eng {
		t.Fatal("a link change rebuilt the engine")
	}
	if eng.FirmwareOf(na) != before || before == nil {
		t.Fatal("a link change restarted the node's firmware")
	}
	if l, _ := eng.PathLossForTest(0, 1); l != 130 {
		t.Fatalf("the link is %.1f dB, want the pinned 130", l)
	}
}
