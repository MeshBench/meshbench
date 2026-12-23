package state

import (
	"github.com/MeshBench/meshbench/internal/firmware/emulated/peripheral"
)

// Lamp is one watched light: whether it is lit, and how many times it has
// changed, so a flash between two frames is still seen to have happened.
type Lamp struct {
	Lit     bool
	Changes int
}

// Screen is one picture from a board's display.
//
// Bits rather than pixels, as the controller holds them: byte n carries eight
// vertical pixels of column n%Width in page n/Width. Kept in that form because
// converting here would lose the only property that makes it worth showing -
// that it is exactly what the firmware drew.
type Screen struct {
	Width, Height int
	// On is the display's own power state. MeshCore switches the panel off
	// after an idle, so a blank picture with On false is a sleeping board and
	// a blank one with On true is a board that cleared its screen. Drawing
	// them the same way reports the first as broken.
	On bool
	// BPP is one for a monochrome panel and sixteen for a colour one. Carried
	// rather than inferred from the size: a wrong guess draws something the
	// firmware did not send.
	BPP  int
	Bits []byte
	// Seq changes when the board draws and not otherwise, so an interface can
	// tell a new picture from the same one arriving again. The panel socket
	// has always kept it; it was thrown away one line short of here, and the
	// two windows that draw a panel each repainted every pixel every frame as
	// a result.
	Seq uint64
}

// Lit reports whether a pixel is on, which only a monochrome panel can answer.
func (s *Screen) Lit(x, y int) bool {
	if s == nil || s.BPP != 1 || x < 0 || y < 0 || x >= s.Width || y >= s.Height {
		return false
	}
	i := (y/8)*s.Width + x
	if i >= len(s.Bits) {
		return false
	}
	return s.Bits[i]&(1<<(y%8)) != 0
}

// At is the colour of a pixel on a colour panel, as RGB565.
func (s *Screen) At(x, y int) (r, g, b uint8, ok bool) {
	if s == nil || s.BPP != 16 || y < 0 || y >= s.Height {
		return 0, 0, 0, false
	}
	return peripheral.RGB565At(s.Bits, s.Width, x, y)
}
