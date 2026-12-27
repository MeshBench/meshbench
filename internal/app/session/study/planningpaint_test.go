package study

import (
	"image/color"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/study/coverage"
)

// The planning questions said a sentence and drew nothing, under a button
// that says it draws the answer on the map.
func TestEachPlanningQuestionIsDrawn(t *testing.T) {
	// Nobody, one repeater, two, three, and a cell with no ground.
	c := &coverage.Combined{Raster: coverage.Raster{Width: 5, Height: 1, Cells: []coverage.Cell{{}, {}, {}, {}, {NoData: true}}},
		ServingCount: []int{0, 1, 2, 3, 0}, BestNode: []int{-1, 0, 0, 1, -1}}
	none := color.NRGBA{}
	for mode, want := range map[string][]color.NRGBA{
		"gaps":       {unreached, none, none, none, none},
		"redundancy": {none, hearsOne, hearsTwo, hearsThree, none},
		"best":       {none, servers[0], none, servers[1], none}, // the line between two areas
	} {
		p := paintAnswer(c, mode, 1, []string{"A", "B"})
		for x, w := range want {
			// What the picture holds, as a PNG would carry it to the map.
			got, _ := color.NRGBAModel.Convert(p.Image.At(x, 0)).(color.NRGBA)
			if !near(got, w) {
				t.Errorf("%s, cell %d: %v, want %v", mode, x, got, w)
			}
		}
		if p.Title == "" || len(p.Key) == 0 || p.NoDataCells != 1 || p.Totals.GapCells != 1 || p.Totals.KnownCells != 4 {
			t.Errorf("%s: %+v %+v", mode, p, p.Totals)
		}
	}
}

func TestTheTotalsAreOfWhatIsDrawn(t *testing.T) {
	no := false
	st, _ := groundStudy(t, &no)
	if _, err := st.Do(t.Context(), "coverage.totals", nil); err == nil {
		t.Error("totals of nothing were answered")
	}
	cov := &state.Coverage{Totals: &state.CoverageTotals{GapCells: 3, KnownCells: 12, SinglePoint: 6}}
	st.HandleInternal("test.draw", func(w *state.World, _ any) (any, error) { w.Coverage = cov; return nil, nil })
	if _, err := st.Do(t.Context(), "test.draw", nil); err != nil {
		t.Fatal(err)
	}
	got, err := st.Do(t.Context(), "coverage.totals", nil)
	if m, _ := got.(map[string]any); err != nil || m["gap_cells"] != 3 || m["known_cells"] != 12 {
		t.Errorf("%v, %v", got, err)
	} else if m["gap_pct"] != 25.0 || m["single_point_pct"] != 50.0 {
		t.Errorf("as shares of the ground: %v", got)
	}
}

// near allows for the rounding of a colour kept premultiplied.
func near(a, b color.NRGBA) bool {
	d := func(x, y uint8) bool { return x-y <= 2 || y-x <= 2 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && a.A == b.A
}

// The image keeps its colours premultiplied and was handed plain ones, so
// every coverage map came out in colours its key does not have.
func TestACoverageMapIsInTheColoursOfItsKey(t *testing.T) {
	r := &coverage.Raster{Width: 3, Height: 1, Cells: []coverage.Cell{
		{OutboundMarginDB: 20, InboundMarginDB: 20}, {OutboundMarginDB: 0, InboundMarginDB: 0}, {OutboundMarginDB: 5, InboundMarginDB: -5}}}
	p := paintCoverage(r, "Mast")
	for x, k := range []int{0, 2, 3} {
		got, _ := color.NRGBAModel.Convert(p.Image.At(x, 0)).(color.NRGBA)
		if !near(got, p.Key[k].Colour) {
			t.Errorf("%s is drawn %v, and its key says %v", p.Key[k].Says, got, p.Key[k].Colour)
		}
	}
}
