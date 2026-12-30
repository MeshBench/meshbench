package dsp

import (
	"math"
	"testing"
)

// This package's own demodulator loses that many single symbols, once its lead
// is taken off it.
func TestSymbolsAreLostAsPredicted(t *testing.T) {
	for sf := 5; sf <= 10; sf++ {
		for _, offDB := range []float64{-3, 0, 3} {
			const tries = 2000
			n := 1 << uint(sf)
			wrong := 0
			noise := math.Pow(10, (ReceiveChainLeadDB(sf)-SymbolSNRdB(sf)+offDB)/10)
			d := Demodulator{SF: sf}
			for i := range tries {
				want := i * 37 % n
				x := Modulator{SF: sf}.ModulateSymbol(want)
				Philox{Seed: 11}.AddAWGN(x, noise, uint64(i*n))
				if got, _ := d.DemodulateSymbol(x); got != want {
					wrong++
				}
			}
			got, want := float64(wrong)/tries, SymbolLoss(sf, math.Pow(10, offDB/10), 1)
			if math.Abs(got-want) > 0.06 {
				t.Errorf("SF%d, %+.0f dB: %.2f wrong, %.2f predicted", sf, offDB, got, want)
			}
		}
	}
}
