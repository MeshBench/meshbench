package links_test

import (
	"strings"
	"testing"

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
