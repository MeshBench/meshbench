package engine_test

import (
	"context"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/rf/antenna"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A repeater reports the noise of the place it stands in, however loud, from
// the moment it starts.
//
//	MESHBENCH_LIVE=1 go test ./internal/sim/engine/ -run TestARepeaterMeasuresItsSite -v
func TestARepeaterMeasuresItsSite(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	ctx := context.Background()
	for _, site := range []float64{0, 10, 25, 40} {
		e := engine.New(flat{}, engine.Config{FreqMHz: 869.618, SF: 8, BandwidthHz: 62_500,
			CodingRate: 4, NoiseFigDB: 6, StepMs: 10, Seed: 7})
		e.Add(scenario.Node{Name: "r", Kind: scenario.SimpleRepeater, HeightAGLm: 10,
			Position: scenario.LatLon{Lat: 56.70, Lon: -3.90}, Radio: scenario.DefaultRadio(),
			Antenna: antenna.Mounted{Pattern: antenna.Collinear{GainDBiPeak: 6}}, TxPowerDBm: 20,
			NoiseFigureDB: 6, SiteNoiseDB: site}, nil)
		if err := e.AttachNative(ctx, 7); err != nil {
			t.Fatal(err)
		}
		_ = e.Run(ctx, 30_000)
		n, _ := e.NodeByName("r")
		sink := &lockedBuffer{}
		n.Firmware.Bridge.Console(sink)
		if err := n.Firmware.Bridge.Type([]byte("stats-radio\r\n")); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 50 && !strings.Contains(sink.String(), "}"); i++ {
			_ = e.Run(ctx, e.NowMs()+200)
		}
		var floor float64
		_, after, _ := strings.Cut(sink.String(), `"noise_floor":`)
		if _, err := fmt.Sscanf(after, "%f", &floor); err != nil {
			t.Fatalf("no noise floor in %q", sink.String())
		}
		if want := -120 + site; math.Abs(floor-want) > 3 {
			t.Errorf("%.0f dB of site noise: it reports %.0f dBm, want about %.0f", site, floor, want)
		}
		_ = e.Close()
	}
}
