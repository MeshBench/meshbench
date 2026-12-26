package links_test

import (
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/rf/environ"
)

// The view read "bare earth" and left the buildings out while the run it stood
// beside was charged for them, so it promised a link the run did not have.
func TestALinkIsPricedThroughTheBuildingsLoaded(t *testing.T) {
	st, ctx, cancel := pairStore(t)
	defer cancel()
	if _, err := st.Do(ctx, "project.open", "../../../../fixtures/fixture-fife-strict.json"); err != nil {
		t.Skip("no fixture:", err)
	}
	a, b := st.Snapshot().Nodes[0], st.Snapshot().Nodes[1]
	pair := map[string]any{"a": a.Name, "b": b.Name}
	if _, err := st.Do(ctx, "link.pair", pair); err != nil {
		t.Skip("no terrain for this pair:", err)
	}
	before := *waitProfile(t, st, a.Name, b.Name)

	// A row of 60 m blocks standing across the path at one end of it.
	dir := t.TempDir()
	lat, lon := a.Lat+(b.Lat-a.Lat)*.02, a.Lon+(b.Lon-a.Lon)*.02
	block := environ.Building{HeightM: 60, Footprint: [][2]float64{
		{lat - .0005, lon - .0005}, {lat - .0005, lon + .0005}, {lat + .0005, lon + .0005}, {lat + .0005, lon - .0005}}}
	x, y, ok := environ.TileFor(block)
	if !ok {
		t.Fatal("the block has no tile")
	}
	if err := environ.WriteTile(dir, x, y, []environ.Building{block}); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		verb string
		p    any
	}{{"rf.environment", map[string]any{"dir": dir}}, {"link.pair", map[string]any{"a": b.Name, "b": a.Name}}} {
		if _, err := st.Do(ctx, step.verb, step.p); err != nil {
			t.Fatal(err)
		}
	}
	after := waitProfile(t, st, b.Name, a.Name)
	if !strings.Contains(after.Assumed, "buildings") || strings.Contains(before.Assumed, "buildings") {
		t.Errorf("said %q before and %q after", before.Assumed, after.Assumed)
	}
	if after.BtoA >= before.AtoB-1 {
		t.Errorf("a 60 m block across the path took the margin from %.1f to %.1f dB", before.AtoB, after.BtoA)
	}
}

// The matrix was emptied and nothing filled it: turning buildings on left every
// link on the map as it was priced over open ground.
func TestTurningBuildingsOnMeasuresTheLinksAgain(t *testing.T) {
	home := t.TempDir()
	for _, k := range []string{"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "APPDATA", "LOCALAPPDATA", "HOME"} {
		t.Setenv(k, home)
	}
	st, ctx, cancel := pairStore(t)
	defer cancel()
	do := func(verb string, p any) {
		t.Helper()
		if _, err := st.Do(ctx, verb, p); err != nil {
			t.Fatal(err)
		}
	}
	do("terrain.allow", map[string]any{"on": false})
	for name, lon := range map[string]float64{"west": -3.05, "east": -3.00} {
		do("nodes.place", map[string]any{"name": name, "kind": "simple-repeater", "lat": 56.2, "lon": lon})
	}
	do("links.recompute", nil)
	margin := func(until func(float64) bool) float64 {
		var db float64
		for range 500 {
			if l := st.Snapshot().Links; len(l) == 1 {
				if db = l[0].MarginDB; until(db) {
					return db
				}
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("the link was not measured again, and still has %.1f dB to spare", db)
		return 0
	}
	open := margin(func(float64) bool { return true })

	dir := t.TempDir()
	block := environ.Building{HeightM: 60, Footprint: [][2]float64{
		{56.1995, -3.0495}, {56.1995, -3.0485}, {56.2005, -3.0485}, {56.2005, -3.0495}}}
	x, y, ok := environ.TileFor(block)
	if !ok {
		t.Fatal("the block has no tile")
	}
	if err := environ.WriteTile(dir, x, y, []environ.Building{block}); err != nil {
		t.Fatal(err)
	}
	do("rf.environment", map[string]any{"dir": dir})
	margin(func(db float64) bool { return db < open-1 })
	do("rf.environment", map[string]any{"on": false})
	margin(func(db float64) bool { return db == open })
}
