package engine

// damageFrom reports what a frame of n bytes loses with its destroyed symbols:
// each one's place, from the header's first, against which of its bits read
// wrong. Symbols of the preamble and sync word count below zero.
//
// The frame's own coding answers it. The preamble is not coded, and losing a
// symbol of what is needed of it is taken as harmless.
func damageFrom(lost map[int]uint64, n int, p phy) damage {
	d := damage{symbols: float64(len(lost))}
	blocks := map[int]map[int]uint64{}
	preamble := 0
	for k, bits := range lost {
		if k < 0 {
			preamble++
			continue
		}
		b, at := 0, k
		if k >= headerBlockSymbols {
			b, at = 1+(k-headerBlockSymbols)/(p.codingRate+4), (k-headerBlockSymbols)%(p.codingRate+4)
		} else {
			d.header++
		}
		if blocks[b] == nil {
			blocks[b] = map[int]uint64{}
		}
		blocks[b][at] = bits
	}
	d.fatal = preamble > 1
	params := p.loraParams(n)
	for b, wrong := range blocks {
		nibbles := params.LostNibbles(b, n, wrong)
		if !anyOf(nibbles) {
			continue
		}
		d.fatal = true
		if b == 0 && !p.framing.implicit {
			d.headerLost = anyOf(nibbles[:headerNibbles])
		}
	}
	return d
}

const (
	headerBlockSymbols = 8
	headerNibbles      = 5
)

func anyOf(of []bool) bool {
	for _, yes := range of {
		if yes {
			return true
		}
	}
	return false
}
