package coverage

import (
	"math"
	"testing"
)

type level struct{}

func (level) ElevationM(_, _ float64) (float64, bool) { return 100, true }

// The raster charged a path the terrain alone, 25 dB kinder than the link and
// the run over the same ground, so the map promised service nobody got.
func TestARasterChargesWhatALinkIsCharged(t *testing.T) {
	station := Endpoint{Name: "s", Lat: 56, Lon: -3, HeightAGLm: 20, TxPowerDBm: 22, SensitivityDBm: -130}
	at := func(o Options) Cell {
		t.Helper()
		o.RemoteHeightAGLm, o.RemoteTxPowerDBm, o.RemoteSensitivityDBm = 1.5, 20, -130
		r := &Raster{South: 56.05, North: 56.05, West: -3, East: -3, Width: 1, Height: 1, FreqMHz: 868}
		if err := Compute(t.Context(), station, level{}, r, o); err != nil {
			t.Fatal(err)
		}
		return r.At(0, 0)
	}
	bare := at(Options{})
	full := at(Options{ExcessLossDB: 25, BuildingLossDB: func(_, _, tx, rx, m float64) float64 {
		if tx != 120 || rx != 101.5 || m < 5000 || m > 6000 {
			t.Errorf("buildings asked about antennas at %v and %v m, %v m apart", tx, rx, m)
		}
		return 6
	}})
	for _, d := range []float64{bare.OutboundMarginDB - full.OutboundMarginDB, bare.InboundMarginDB - full.InboundMarginDB} {
		if math.Abs(d-31) > 1e-9 {
			t.Errorf("a path 31 dB worse came out %.2f dB worse", d)
		}
	}
}
