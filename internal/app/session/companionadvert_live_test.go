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

// A companion that hears another's advert holds it as a contact without
// anybody pressing Refresh: the firmware stores it and pushes the news, and
// the session reads the list again, as the phone app does. Direct messages
// can only go to a contact, so a phone that never learns its contacts can
// never send one.
func TestLiveAnAdvertHeardBecomesAContact(t *testing.T) {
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
	for _, n := range []string{"Teller", "Listener"} {
		if _, err := st.Do(ctx, "companion.connect", map[string]any{"node": n}); err != nil {
			t.Fatalf("connect %s: %v", n, err)
		}
	}
	if err := s.eng.Run(ctx, 2000); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Do(ctx, "companion.advert", map[string]any{"node": "Teller", "flood": true}); err != nil {
		t.Fatal(err)
	}
	// One contiguous run for the advert's airtime, as the send test needs;
	// then the push is noticed and the list asked for, and answered.
	for _, ms := range []uint32{10000, 13000, 16000} {
		if err := s.eng.Run(ctx, ms); err != nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
		s.collectWaiting()
	}
	if err := s.eng.Run(ctx, 2000); err != nil {
		t.Fatal(err)
	}
	l := s.comps["Listener"]
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, c := range l.contacts {
		if c.Name == "Teller" {
			return
		}
	}
	t.Fatalf("Listener holds %d contacts, not Teller; its transcript:\n%v", len(l.contacts), l.last)
}
