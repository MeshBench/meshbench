package energy_test

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/mesh/energy"
)

// The light on a tilted panel against PVGIS, the European Commission's solar
// service: a published record nobody here worked out. Month by month, because
// a year's total hid a December that was a third low.
func TestTheLightOnAPanelAgreesWithPVGIS(t *testing.T) {
	for _, c := range []struct {
		file     string
		lat, lon float64
	}{{"edinburgh", 55.9, -3.2}, {"lisbon", 38.7, -9.1}} {
		f, err := os.Open("testdata/pvgis-" + c.file + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		// A perfect 1 kW panel's watts are the light on it in W/m².
		south := energy.Panel{PeakW: 1000, TiltDeg: 50, AzimuthDeg: 180, SoilingFactor: 1, ChargeEfficiency: 1}
		east := energy.Panel{PeakW: 1000, TiltDeg: 90, AzimuthDeg: 90, SoilingFactor: 1, ChargeEfficiency: 1}
		var got, want [2][12]float64
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if strings.HasPrefix(sc.Text(), "#") {
				continue
			}
			var hour, minute int
			var ghi, sky, onSouth, onEast float64
			if _, err := fmt.Sscan(sc.Text(), &hour, &minute, &ghi, &sky, &onSouth, &onEast); err != nil {
				t.Fatal(err)
			}
			day := hour/24 + 1
			sun := energy.SunAt(c.lat, c.lon, day, float64(hour%24)+float64(minute)/60)
			h, m := energy.Hour{GHIWM2: ghi, DiffuseWM2: sky}, min((day-1)*12/365, 11)
			got[0][m] += south.HarvestFromHour(sun, h)
			got[1][m] += east.HarvestFromHour(sun, h)
			want[0][m] += onSouth
			want[1][m] += onEast
		}
		_ = f.Close()
		for k, side := range []string{"tilted 50 south", "wall facing east"} {
			for m := range 12 {
				if r := got[k][m] / want[k][m]; math.IsNaN(r) || math.Abs(r-1) > 0.08 {
					t.Errorf("%s, %s, month %d: %.2f of PVGIS", c.file, side, m+1, r)
				}
			}
		}
	}
}
