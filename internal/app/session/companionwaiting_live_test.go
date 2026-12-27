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

// A message that reached a companion with no phone on it waits in the node, and
// the chat opened afterwards showed "Nothing on this channel yet".
func TestLiveAMessageWaitsForThePhone(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	radio := scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62500, SpreadFactor: 8, CodingRate: 4}
	mk := func(name string, lon float64) scenario.Node {
		return scenario.Node{Name: name, Kind: scenario.Companion, Position: scenario.LatLon{Lat: 56.7, Lon: lon}, HeightAGLm: 2,
			Antenna: antenna.Mounted{Pattern: antenna.Dipole{}, Polarisation: "vertical"}, TxPowerDBm: 14, NoiseFigureDB: 6, Radio: radio}
	}
	st := state.New(10)
	s := &Sim{gpuAsked: true}
	Register(st, s)
	go st.Run(ctx)
	s.build([]scenario.Node{mk("Teller", -3.900), mk("Listener", -3.901)}, 869.618)
	if err := s.eng.AttachNative(ctx, 4419); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	do := func(verb string, p map[string]any) {
		t.Helper()
		if _, err := st.Do(ctx, verb, p); err != nil {
			t.Fatalf("%s: %v", verb, err)
		}
	}
	run := func(ms uint32) {
		t.Helper()
		if err := s.eng.Run(ctx, s.eng.NowMs()+ms); err != nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
		s.collectWaiting()
	}
	do("companion.connect", map[string]any{"node": "Teller"})
	run(2000)
	for _, text := range []string{"one", "two"} {
		do("companion.send", map[string]any{"node": "Teller", "text": text})
		run(8000)
	}
	do("companion.connect", map[string]any{"node": "Listener"})
	for range 6 {
		run(1000)
	}
	heardOnListener(t, s, 2)
	// Adding a node or a reset remakes the network under an open chat, and
	// the chat went on listening to the process that had gone.
	s.buildSeeded(s.nodes, s.freqMHz, 1)
	if err := s.eng.AttachNative(ctx, 4419); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		run(1000)
	}
	do("companion.send", map[string]any{"node": "Teller", "text": "three"})
	for range 8 {
		run(1000)
	}
	heardOnListener(t, s, 3)
}

func heardOnListener(t *testing.T, s *Sim, want int) {
	t.Helper()
	l := s.comps["Listener"]
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.messages) != want {
		t.Fatalf("the phone was handed %d messages, not the %d it was sent; its transcript:\n%v", len(l.messages), want, l.last)
	}
}
