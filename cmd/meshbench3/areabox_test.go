package main

import (
	"slices"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

func TestAnEmptyMapHasTheStudyAreaToOpenOn(t *testing.T) {
	ring := func(p ...state.Point) state.Area { return state.Area{Rings: [][]state.Point{p}} }
	got := areaBox([]state.Area{
		ring(state.Point{Lat: 53, Lon: -4}, state.Point{Lat: 53.2, Lon: -3.8}),
		ring(state.Point{Lat: 52.9, Lon: -3.9}, state.Point{Lat: 53.1, Lon: -3.5}),
	})
	if want := []float64{-4, 52.9, -3.5, 53.2}; !slices.Equal(got, want) {
		t.Errorf("the box is %v, not %v", got, want)
	}
	if got := areaBox(nil); got != nil {
		t.Errorf("no areas still gave a box: %v", got)
	}
}

// The study area was a name in a panel: nothing on the map said where it was.
func TestAStudyAreaIsOutlined(t *testing.T) {
	square := []state.Point{{Lat: 1, Lon: 2}, {Lat: 1, Lon: 3}, {Lat: 2, Lon: 3}}
	got := areaLines([]state.Area{{Name: "A", Rings: [][]state.Point{square}, Holes: [][]state.Point{square}}})
	if len(got) != 2 || len(got[0]) != 4 || got[0][0] != [2]float64{2, 1} || got[0][3] != got[0][0] {
		t.Errorf("outlined as %v", got)
	}
	if none := areaLines(nil); none == nil || len(none) != 0 {
		t.Errorf("no area is outlined as %v", none)
	}
}
