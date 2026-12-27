package session

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// ridge is flat ground with a wall across one line of longitude, so that which
// side of it a node stands on decides what the node can hear.
type ridge struct{ missing *bool }

func (r ridge) ElevationM(_, lon float64) (float64, bool) {
	if r.missing != nil && *r.missing {
		return 0, false
	}
	if math.Abs(lon+3.30) < 0.01 {
		return 900, true
	}
	return 10, true
}

func overRidge(t *testing.T, missing *bool) (*state.Store, *Sim) {
	t.Helper()
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	st, s := aNetwork(t)
	s.persist, s.gpuAsked, s.terr = true, true, ridge{missing}
	nodes := []scenario.Node{repeaterNode("West Lomond"), repeaterNode("Dunfermline")}
	nodes[0].Position.Lat, nodes[0].Position.Lon = 56.20, -3.40
	nodes[1].Position.Lat, nodes[1].Position.Lon = 56.20, -3.20
	s.build(nodes, 869.618)
	t.Cleanup(func() { _ = s.eng.Close() })
	s.warm(st, 2)
	waitWarmed(t, s, "the first warm")
	return st, s
}

// A network whose node was moved and measured there opens again with the links
// of the places it was drawn at, not of the place the node was dragged to.
// Moving it is what measures them: nobody has to ask for the links again.
func TestAMovedNodesLinksAreNotFiledUnderTheOldLayout(t *testing.T) {
	st, s := overRidge(t, nil)
	drawn := append([]scenario.Node(nil), s.nodes...)
	before, _ := s.eng.PathLossForTest(0, 1)

	if _, err := st.Do(t.Context(), "nodes.move", map[string]any{
		"node": "West Lomond", "lat": 56.21, "lon": -3.21}); err != nil {
		t.Fatal(err)
	}
	waitLinks(t, st)
	moved, _ := s.eng.PathLossForTest(0, 1)
	if moved > before-20 {
		t.Fatalf("moving out from behind the ridge changed the loss from %.1f to %.1f dB", before, moved)
	}
	if s.nodes[0].Position.Lon != -3.21 {
		t.Error("the scenario still has the node where it was, so a rebuild would put it back")
	}

	saved := loadMatrix(s.matrixDir(), geometryFingerprint(drawn, 869.618, ""))
	if got := saved[[2]int{0, 1}] + s.excessLossDB; math.Abs(got-before) > 0.01 {
		t.Errorf("the layout as drawn reads back %.1f dB from disk; it measured %.1f", got, before)
	}
}

// A result that arrives after another measurement has started is of the old
// layout, and does not stand over the new one's.
func TestAReplacedMeasurementIsNotPublished(t *testing.T) {
	st, s := overRidge(t, nil)
	stale := []state.Link{{A: 0, B: 1, MarginDB: 99, Known: true}}
	ctx, cancel := context.WithCancel(t.Context())
	hand := func(replaced bool) int {
		m := measuredLinks{links: stale, replaced: func() bool { return replaced }}
		if _, err := st.Do(t.Context(), "links.set", m); err != nil {
			t.Fatal(err)
		}
		return len(st.Snapshot().Links)
	}
	if s.replacedWarm(ctx) || !s.finishWarm(ctx) {
		t.Error("a measurement still wanted was turned away")
	}
	cancel()
	if !s.replacedWarm(ctx) || s.finishWarm(ctx) {
		t.Error("a replaced measurement was taken as finished")
	}
	if n := hand(true); n != 0 {
		t.Fatalf("a replaced measurement put %d links on the map", n)
	}
	if n := hand(false); n != 1 {
		t.Fatalf("a measurement still wanted put %d links on the map", n)
	}
}

// Ground that arrives after a network was measured is walked when somebody asks
// for the links again; the refusal from before it arrived does not stand.
func TestGroundThatArrivesLaterIsMeasured(t *testing.T) {
	missing := true
	st, s := overRidge(t, &missing)
	if _, ok := s.eng.PathLossForTest(0, 1); ok {
		t.Fatal("a pair with no ground under it was priced")
	}
	missing = false
	if _, err := st.Do(t.Context(), "links.recompute", nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.eng.PathLossForTest(0, 1); !ok {
		t.Error("the ground is here and the pair is still refused")
	}
}

// waitLinks waits for the pair to be published as a link. Behind the ridge it is
// none, so this is the measurement after the move and not the one before it, and
// a warm publishes after it has saved.
func waitLinks(t *testing.T, st *state.Store) {
	t.Helper()
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if len(st.Snapshot().Links) == 1 {
			return
		}
	}
	t.Fatal("the links were never measured again")
}
