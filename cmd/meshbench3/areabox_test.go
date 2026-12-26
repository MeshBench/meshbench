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
