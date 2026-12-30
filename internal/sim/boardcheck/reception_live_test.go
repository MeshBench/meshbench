package boardcheck

import (
	"context"
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// An emulated board's own firmware is asked what it heard: how strong the last
// packet was, and how many it could not read. MESHBENCH_LIVE=1, with the
// published builds in the cache.
func TestABoardKnowsHowWellItHeard(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	const nearSNR = -6.0
	for _, board := range []string{"RAK_4631", "Heltec_v3"} {
		t.Run(board, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancel()
			radio := scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62_500,
				SpreadFactor: 8, CodingRate: 4}
			build := func(dBm float64) *engine.Engine {
				e := engine.New(flatEarth{}, engine.Config{FreqMHz: 869.618, SF: 8,
					BandwidthHz: 62_500, CodingRate: 4, NoiseFigDB: 6, StepMs: 10, Seed: 4417})
				e.Add(scenario.Node{Name: board, Kind: scenario.SimpleRepeater, Radio: radio,
					Position: scenario.LatLon{Lat: 56.7, Lon: -3.9}, HeightAGLm: 10, NoiseFigureDB: 6,
					Firmware: scenario.FirmwareRef{Role: "simple_repeater", Version: "v1.19.0", Board: board}}, nil)
				// Two transmitters with no firmware, driven by the test.
				for _, name := range []string{"one", "two"} {
					e.Add(scenario.Node{Name: name, Kind: scenario.SDRObserver, Radio: radio,
						Position: scenario.LatLon{Lat: 56.7, Lon: -3.88}, HeightAGLm: 10, TxPowerDBm: dBm}, nil)
				}
				return e
			}
			at := 0.0
			for _, m := range build(0).LinkMargins() {
				if m.From == 1 && m.To == 0 {
					at = m.MarginDB + dsp.RequiredSNRdB[8]
				}
			}
			e := build(nearSNR - at)
			defer func() { _ = e.Close() }()
			if err := e.AttachNative(ctx, 4417); err != nil {
				t.Skipf("not started: %v", err)
			}
			under, _ := e.NodeByName(board)
			said, ok := under.Firmware.Backend.(interface{ ConsoleLog() ([]byte, error) })
			if !ok {
				t.Skip("no console to ask through")
			}
			// ask types a command until its answer holds the field.
			ask := func(cmd, field string) float64 {
				t.Helper()
				find := regexp.MustCompile(`"` + field + `":(-?[0-9.]+)`)
				for range 20 {
					before, _ := said.ConsoleLog()
					_ = under.Firmware.Bridge.Type([]byte(cmd + "\r\n"))
					settle(ctx, e, 3_000)
					after, _ := said.ConsoleLog()
					if m := find.FindSubmatch(after[len(before):]); m != nil {
						v, _ := strconv.ParseFloat(string(m[1]), 64)
						return v
					}
				}
				t.Fatalf("%s never answered with %s", cmd, field)
				return 0
			}
			errorsBefore := ask("stats-packets", "recv_errors")

			// A frame loud enough to lock, with another landing on its payload.
			long, short := make([]byte, 200), make([]byte, 20)
			for i := range long {
				long[i] = byte(i*29 + 7)
			}
			e.InjectFrame(1, long)
			settle(ctx, e, 1_200)
			e.InjectFrame(2, short)
			settle(ctx, e, 4_000)
			if got := ask("stats-packets", "recv_errors"); got <= errorsBefore {
				t.Errorf("recv_errors still %v after a frame was lost to a collision", got)
			}

			e.InjectFrame(1, short)
			settle(ctx, e, 4_000)
			want := 0.0
			for _, ev := range e.Events() {
				if ev.To == board && ev.Kind == "rx" {
					want = ev.SNRdB
				}
			}
			if want == 0 {
				t.Fatal("the frame never arrived")
			}
			if got := ask("stats-radio", "last_snr"); got < want-0.3 || got > want+0.3 {
				t.Errorf("the board says it heard %.2f dB, and %.2f arrived", got, want)
			}
		})
	}
}
