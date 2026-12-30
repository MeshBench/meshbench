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
//
// part is how much of the symbol the noise lasts for. Shorter noise is smoother
// across the bins, so fewer of them are chances to beat the symbol's own.
func SymbolLoss(sf int, noise, part float64) float64 {
	return lossAmong(sf, noise, chances(math.Pow(2, float64(sf)), part))
}

// SyncSymbolLoss is SymbolLoss for a symbol of the sync word, which is only
// looked for in the bins of its sixteen values and those beside them.
func SyncSymbolLoss(sf int, noise, part float64) float64 {
	n := math.Pow(2, float64(sf))
	return lossAmong(sf, noise, chances(min(n, 3*n/syncStep, 3*16), part))
}

// chances is how many separate tries noise that lasts for part of a symbol has
// in that many bins: Rice's count of the peaks of a smooth random spectrum.
func chances(bins, part float64) float64 {
	apart := max(bins*part, 1.5)
	return min(bins, apart*math.Sqrt(math.Pi*max(math.Log(apart), 1)/3))
}

func lossAmong(sf int, noise, bins float64) float64 {
	if noise <= 0 {
		return 0
	}
	own := math.Sqrt(float64(sf) * math.Ln2 / noise)
	return 0.5 * math.Erfc(own-math.Sqrt(math.Log(bins)))
}
