package engine_test

import (
	"bytes"
	"context"
	"math"
	"os"
	"regexp"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

type heardConsole struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (h *heardConsole) Write(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.buf.Write(p)
}

func (h *heardConsole) last(find *regexp.Regexp) (float64, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	all := find.FindAllSubmatch(h.buf.Bytes(), -1)
	if len(all) == 0 {
		return 0, false
	}
	v, err := strconv.ParseFloat(string(all[len(all)-1][1]), 64)
	return v, err == nil
}

// Real MeshCore firmware beside a noisy mast measures the noise that is there.
// MESHBENCH_LIVE=1, with the builds named below in the cache.
func TestFirmwareMeasuresTheNoiseAroundIt(t *testing.T) {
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
			e := engine.New(flat{100}, engine.Config{FreqMHz: 869.618, SF: 8,
				BandwidthHz: 62_500, CodingRate: 4, NoiseFigDB: 6, StepMs: 10, Seed: 4417})
			defer func() { _ = e.Close() }()
			radio := scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62_500,
				SpreadFactor: 8, CodingRate: 4}
			n := node(name, 56.7, -3.9, 22)
			n.Radio, n.Firmware = radio, fw
			e.Add(n, nil)
			mast := node("mast", 56.7, -3.5, 20)
			mast.Kind, mast.Radio = scenario.Emitter, radio
			e.Add(mast, nil)
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancel()
			if err := e.AttachNative(ctx, 4417); err != nil {
				t.Skipf("not started: %v", err)
			}
			bridge := e.Nodes()[0].Firmware.Bridge
			said := &heardConsole{}
			bridge.Console(said)
			floor := regexp.MustCompile(`"noise_floor":(-?[0-9]+)`)
			got := 0.0
			for ctx.Err() == nil {
				if err := e.Run(ctx, e.NowMs()+3000); err != nil {
					t.Fatal(err)
				}
				want := e.ChannelLevelForTest(e.NowMs(), 0)
				if want < -110 {
					t.Fatalf("the mast adds nothing: %.1f dBm", want)
				}
				if v, ok := said.last(floor); ok && v != 0 {
					got = v
					if math.Abs(got-want) <= 1.5 {
						t.Logf("it measured %.0f dBm where there is %.1f", got, want)
						return
					}
				}
				_ = bridge.Type([]byte("stats-radio\r\n"))
				time.Sleep(100 * time.Millisecond)
			}
			t.Fatalf("its noise floor is %.0f dBm where there is %.1f", got,
				e.ChannelLevelForTest(e.NowMs(), 0))
		})
	}
}
