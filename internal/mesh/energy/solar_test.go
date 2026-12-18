package energy_test

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/mesh/energy"
)

// Measured light on a December noon in Perthshire: a panel tilted south must
// beat the same panel flat, and one facing north must lose to both, or the
// split into direct and diffuse light is wrong.
func TestMeasuredSunFavoursASouthTiltInWinter(t *testing.T) {
	sun := energy.SunAt(56.72, -3.72, 355, 12)
	const ghi = 180 // a bright winter noon, W/m²
	flat := energy.Panel{PeakW: 50}
	south := energy.Panel{PeakW: 50, TiltDeg: 60, AzimuthDeg: 180}
	north := energy.Panel{PeakW: 50, TiltDeg: 60, AzimuthDeg: 0}
	f, s, n := flat.HarvestFromGHIW(sun, 355, ghi), south.HarvestFromGHIW(sun, 355, ghi), north.HarvestFromGHIW(sun, 355, ghi)
	if !(s > f && f > n) {
		t.Fatalf("south %.2f W, flat %.2f W, north %.2f W: want south > flat > north", s, f, n)
	}
	if w := south.HarvestFromGHIW(energy.SunAt(56.72, -3.72, 355, 0.5), 355, ghi); w != 0 {
		t.Fatalf("midnight harvest %.2f W, want 0", w)
	}
}

// Voltage must rise with charge for every chemistry, or a reading stands for
// two charges and the cut-off can trip on a nearly full pack.
func TestPackVoltageRisesWithCharge(t *testing.T) {
	for _, c := range []energy.Chemistry{energy.LiIon, energy.LiFePO4, energy.Alkaline} {
		b := energy.Battery{Chemistry: c, Cells: 1}
		last := 0.0
		for i := 0; i <= 1000; i++ {
			v := b.VoltageAt(float64(i) / 1000)
			if v < last {
				t.Fatalf("%s: %.3f V at %.1f%% after %.3f V", c, v, float64(i)/10, last)
			}
			last = v
		}
		if got := b.SoCAt(b.VoltageAt(0.62)); got < 0.615 || got > 0.625 {
			t.Fatalf("%s: SoCAt(VoltageAt(62%%)) = %.3f", c, got)
		}
	}
}
