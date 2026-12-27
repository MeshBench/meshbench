package boundary_test

import (
	"context"
	"net/http"
	"testing"
)

// A hill has a point and no outline, and asking for one was answered with "no
// place called".
func TestAHillIsTheCountryRoundIt(t *testing.T) {
	c, _ := serve(t, http.StatusOK, `[
		{"name":"Moel Siabod","category":"natural","type":"peak","lat":"53.0732","lon":"-3.9340",
		 "geojson":{"type":"Point","coordinates":[-3.934,53.0732]}},
		{"name":"Moel Siabod Cafe","category":"amenity","type":"cafe","lat":"53.1","lon":"-3.9",
		 "geojson":{"type":"Point","coordinates":[-3.9,53.1]}}]`)
	found, err := c.Search(context.Background(), "Moel Siabod")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].Kind != "peak" {
		t.Fatalf("wanted the hill alone, got %+v", found)
	}
	r := found[0].Boundaries[0].Rings[0]
	if lo, hi := r[0], r[2]; lo.Lat >= 53.0732 || hi.Lat <= 53.0732 || lo.Lon >= -3.934 || hi.Lon <= -3.934 {
		t.Errorf("the box %v is not round the hill", r)
	}
}
