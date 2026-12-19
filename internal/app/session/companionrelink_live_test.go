package session

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/antenna"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A build change restarts the node behind an open app link. The link used to
// stay "connected" onto the old process and hear nothing from the new one; it
// is now reopened, and the new firmware answers on it.
func TestLiveCompanionLinkAnswersAfterBuildChange(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	radio := scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62500, SpreadFactor: 8, CodingRate: 4}
	n := scenario.Node{
		Name: "Phone", Kind: scenario.Companion,
		Position: scenario.LatLon{Lat: 56.7, Lon: -3.9}, HeightAGLm: 2,
		Antenna:    antenna.Mounted{Pattern: antenna.Dipole{}, Polarisation: "vertical"},
		TxPowerDBm: 14, NoiseFigureDB: 6, Radio: radio,
	}
	st := state.New(10)
	s := &Sim{gpuAsked: true}
	Register(st, s)
	st.HandleInternal("test.refresh", func(w *state.World, _ any) (any, error) {
		s.refreshCompanions(w)
		return nil, nil
	})
	go st.Run(ctx)
	s.build([]scenario.Node{n}, 869.618)
	if err := s.eng.AttachNative(ctx, 4417); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := st.Do(ctx, "companion.connect", map[string]any{"node": "Phone"}); err != nil {
		t.Fatal(err)
	}
	if err := s.eng.Run(ctx, 2000); err != nil {
		t.Fatal(err)
	}
	if !s.comps["Phone"].Answered() {
		t.Fatal("the link never answered before the change")
	}
	// A build other than the one it booted, from the installed set, so the
	// test changes something; skipped where it is not there.
	version := "companion-v1.19.0"
	if _, err := os.Stat(os.ExpandEnv("$HOME/.cache/meshbench/firmware/native/" + version)); err != nil {
		t.Skip("needs the native build " + version)
	}
	if _, err := st.Do(ctx, "node.set_firmware", map[string]any{"node": "Phone", "version": version}); err != nil {
		t.Fatalf("set_firmware: %v", err)
	}
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		// Run takes an end time, not a duration.
		if err := s.eng.Run(ctx, s.eng.NowMs()+500); err != nil {
			t.Fatal(err)
		}
		// The readout refresh a playing window makes ten times a second, on
		// the store, which is where a silent link has its opening repeated.
		if _, err := st.Do(ctx, "test.refresh", nil); err != nil {
			t.Fatal(err)
		}
		r, err := st.Do(ctx, "companion.state", map[string]any{"node": "Phone"})
		if err == nil {
			m, _ := r.(map[string]any)
			recent, _ := m["recent"].([]string)
			reopened := false
			for _, l := range recent {
				reopened = reopened || strings.Contains(l, "link reopened")
			}
			if reopened && m["link"] == "connected" {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	r, _ := st.Do(ctx, "companion.state", map[string]any{"node": "Phone"})
	t.Fatalf("the link did not answer after the build change: %v\nlog: %q", r, st.Snapshot().Log)
}
