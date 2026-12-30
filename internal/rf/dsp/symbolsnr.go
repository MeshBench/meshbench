package dsp

import "math"

// SymbolSNRdB is the ratio at which half of single symbols come out wrong,
// which is lower than a whole frame needs, having many chances to lose one.
//
// A symbol is lost when the largest of 2^SF noise bins beats its own, and the
// largest of N such bins is ln N times the average one.
func SymbolSNRdB(sf int) float64 {
	n := math.Pow(2, float64(sf))
	return 10*math.Log10(math.Log(n)/n) + ReceiveChainLeadDB(sf)
}

// SymbolLoss is the chance of losing a symbol under that many times the noise
// SymbolSNRdB allows: its own bin is a steady amplitude with noise around it,
// and has to stay above what the largest of the others reaches.
func SymbolLoss(sf int, noise float64) float64 {
	if noise <= 0 {
		return 0
	}
	largest := math.Sqrt(float64(sf) * math.Ln2)
	return 0.5 * math.Erfc(largest*(1/math.Sqrt(noise)-1))
}
