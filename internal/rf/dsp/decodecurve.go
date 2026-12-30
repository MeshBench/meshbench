package dsp

import "math"

// How a LoRa receiver fails as a signal weakens, for code that has a level and
// no samples. The shape was measured on this package's own receive chain at
// SF7 to SF12, 20 to 180 bytes; the level is Semtech's. docs/shortcomings.md
// has the numbers.

// LimitSNRdB is the published limit: 1% of 64-byte frames at CR 4/5 are lost.
func LimitSNRdB(sf int) float64 {
	if v, ok := RequiredSNRdB[sf]; ok {
		return v
	}
	if sf < 5 {
		return RequiredSNRdB[5]
	}
	return RequiredSNRdB[12]
}

// receiveChainLeadDB is how much weaker a frame this package's receive chain
// decodes than Semtech publishes for the part: 64 bytes at CR 4/5, half lost.
var receiveChainLeadDB = map[int]float64{7: -0.35, 8: -0.14, 9: 0.17, 10: 0.40, 11: 0.61, 12: 1.06}

// ReceiveChainLeadDB is the noise to add to a receiver's samples for the chain
// to lose the frames the part would. SF5 and SF6 have not been measured.
func ReceiveChainLeadDB(sf int) float64 { return receiveChainLeadDB[sf] }

// DecodeSNRdB is the SNR at which half of these frames decode, and the standard
// deviation of the bell curve they are lost along. cr is 1 for 4/5 to 4 for 4/8.
func DecodeSNRdB(sf, cr, frameBytes int) (half, spread float64) {
	// Against 64 bytes: more symbols, more chances to lose one.
	longer := math.Log(float64(max(frameBytes, 8)) / 64)
	if cr >= 3 { // 4/7 and 4/8 repair a bit; 4/5 and 4/6 only notice it.
		return LimitSNRdB(sf) - 2.4 + 0.23*longer, clamp(0.85-0.13*longer, 0.5, 1.05)
	}
	return LimitSNRdB(sf) - 1.65 + 0.43*longer, clamp(0.7-0.15*longer, 0.5, 1.05)
}

// PreambleSNRdB is where half of preambles are still found. It is below
// DecodeSNRdB: a receiver locks on to frames too weak to read.
func PreambleSNRdB(sf int) float64 { return LimitSNRdB(sf) - 3 }

// TraceSNRdB is where nothing is found at all.
func TraceSNRdB(sf int) float64 { return LimitSNRdB(sf) - 6 }

func clamp(v, lo, hi float64) float64 { return min(max(v, lo), hi) }
