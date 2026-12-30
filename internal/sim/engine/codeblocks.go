package engine

// damageFrom reports what a frame of n bytes loses with its destroyed symbols:
// each one's place, from the header's first, against which of its bits read
// wrong. Symbols before the data count below zero.
//
// The frame's own coding answers it. The sync word has none, so either symbol
// of it loses the frame; one of the two downchirps after it is enough to find
// the data, and every symbol needed of the preamble has to be there.
func damageFrom(lost map[int]uint64, n int, p phy) damage {
	d := damage{symbols: float64(len(lost))}
	blocks := map[int]map[int]uint64{}
	preamble := 0
	for k, bits := range lost {
		if k < syncA {
			preamble++
		}
		if k < 0 {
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
	_, a := lost[syncA]
	_, b := lost[syncB]
	_, down1 := lost[downchirp1]
	_, down2 := lost[downchirp2]
	d.fatal = a || b || down1 && down2 || preamble > 0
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
