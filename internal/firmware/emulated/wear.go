package emulated

import (
	"encoding/binary"
	"os"
	"path/filepath"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// Erases a sector is good for: the nRF52840's own flash by Nordic's product
// specification, and the flash chips on the boards here by their datasheets.
const (
	nrf52Endurance = 10_000
	norEndurance   = 100_000
)

// wearPath is where the emulator counts a chip's erases. It goes when the node
// is wiped, which makes it a new board.
func (e *EmulatedNode) wearPath(chip string) string {
	return filepath.Join(e.Dir, chip+".wear")
}

// Wear is how worn each of the board's flash chips is. None from an emulator
// that does not count.
func (e *EmulatedNode) Wear() []firmware.Wear {
	chips := []firmware.Wear{{Key: "flash", Label: "Flash", Rated: norEndurance}}
	if e.Emulator == Renode {
		chips[0].Rated = nrf52Endurance
		if e.QSPI != nil {
			chips = append(chips, firmware.Wear{Key: "qspi", Label: "External flash", Rated: norEndurance})
		}
	}
	var out []firmware.Wear
	for _, c := range chips {
		b, err := os.ReadFile(e.wearPath(c.Key))
		if err != nil {
			continue
		}
		for i := 0; i+4 <= len(b); i += 4 {
			n := binary.LittleEndian.Uint32(b[i:])
			if n == 0 {
				continue
			}
			c.Worn++
			c.Total += uint64(n)
			if n > c.Busiest {
				c.Busiest, c.At = n, int64(i/4)*storeBlock
			}
		}
		c.Run = c.Busiest - min(c.Busiest, e.wearAtStart[c.Key])
		out = append(out, c)
	}
	return out
}

func (e *EmulatedNode) busiest() map[string]uint32 {
	at := map[string]uint32{}
	for _, c := range e.Wear() {
		at[c.Key] = c.Busiest
	}
	return at
}
