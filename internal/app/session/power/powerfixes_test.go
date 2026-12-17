package power

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

func powerSession(t *testing.T) (*state.Store, *session.Sim, context.Context) {
	t.Helper()
	st, sm := session.Boot(session.Options{NoPrefs: true, Headless: true})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go st.Run(ctx)
	if _, err := st.Do(ctx, "project.new", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Do(ctx, "nodes.place", map[string]any{"name": "R", "kind": "simple-repeater", "lat": 56.2, "lon": -3.2}); err != nil {
		t.Fatal(err)
	}
	return st, sm, ctx
}

// Looking at a node's power readings makes it a wiring with defaults; that
// must not make it a node whose power was set, or a run would go differently
// for having been looked at.
func TestLookingAtANodesPowerDoesNotSetIt(t *testing.T) {
	_, sm, _ := powerSession(t)
	wired := map[string]*wiring{}
	wiringOf(wired, "R")
	if ok, got, _ := batteryCheck(sm, wired, &state.World{}, state.Assertion{}); ok || got != "no node has its power set" {
		t.Errorf("a node only looked at counted: ok=%v %q", ok, got)
	}
	if ok, got, _ := batteryCheck(sm, wired, &state.World{}, state.Assertion{Node: "R"}); ok || got != "no battery set on R" {
		t.Errorf("a node only looked at counted by name: ok=%v %q", ok, got)
	}
}

// A pack put back after "none" is a whole pack, with a chemistry and a
// cut-off, and a panel put back faces the way a default one does.
func TestAPartPutBackAfterNoneStartsFromTheDefault(t *testing.T) {
	sp := session.Supply{NoBattery: true, NoPanel: true}
	wr := &wiring{day: time.Date(2025, 12, 21, 0, 0, 0, 0, time.UTC)}
	if _, err := apply(map[string]any{"capacity_mah": 2000.0, "panel_w": 50.0}, &sp, wr); err != nil {
		t.Fatal(err)
	}
	b, p := sp.Battery, sp.Panel
	if sp.NoBattery || b.CapacityMAh != 2000 || b.Chemistry == "" || b.CutoffV <= 0 {
		t.Errorf("battery put back: %+v", b)
	}
	d := session.DefaultPanel()
	if sp.NoPanel || p.PeakW != 50 || p.TiltDeg != d.TiltDeg || p.AzimuthDeg != d.AzimuthDeg {
		t.Errorf("panel put back: %+v, want the default's tilt and facing", p)
	}
}

// A year fetched for a square the node's panel has left is not put on it.
func TestAWeatherYearForAPlaceLeftIsDropped(t *testing.T) {
	_, sm, _ := powerSession(t)
	wr := &wiring{day: time.Date(2025, 12, 21, 0, 0, 0, 0, time.UTC)}
	if !stillWanted(sm, weatherDone{node: "R", year: 2025, lat: 56.2, lon: -3.2}, wr) {
		t.Fatal("the year for the node's own square was dropped")
	}
	if stillWanted(sm, weatherDone{node: "R", year: 2025, lat: 57.0, lon: -4.0}, wr) {
		t.Error("a year for another square was kept")
	}
	if stillWanted(sm, weatherDone{node: "R", year: 2024, lat: 56.2, lon: -3.2}, wr) {
		t.Error("a year the day is no longer in was kept")
	}
}

// A year at a node's measured draw is refused before the run has measured
// one, rather than run at a boot's current or at none.
func TestAYearAtTheMeasuredDrawWantsARunFirst(t *testing.T) {
	st, _, ctx := powerSession(t)
	if _, err := st.Do(ctx, "energy.enable", map[string]any{"on": true}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = st.Do(ctx, "energy.enable", map[string]any{"on": false}) })
	if _, err := st.Do(ctx, "node.power", map[string]any{"node": "R", "capacity_mah": 3000.0, "panel_w": 5.0}); err != nil {
		t.Fatal(err)
	}
	_, err := st.Do(ctx, "power.year", map[string]any{"node": "R"})
	if err == nil || !strings.Contains(err.Error(), "play at least a minute") {
		t.Fatalf("a year before any run: %v", err)
	}
	v, err := st.Do(ctx, "power.year", map[string]any{"node": "R", "duty_pct": 2.0})
	if err != nil {
		t.Fatal(err)
	}
	if m := v.(map[string]any); m["measured_by"] != "duty" || len(m["soc"].([]float64)) != 365 {
		t.Errorf("a year at a named duty: %v", m["measured_by"])
	}
}
