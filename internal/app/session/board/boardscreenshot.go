// A picture of a board's display, written to disk.
//
// board.screen answers "did anything change" as a number, which is enough for
// a script driving a menu. This is the other half: the frame as a PNG, for the
// times the question is "show me" - a proof a firmware navigates, a bug report,
// a screenshot in a doc. It reads the same framebuffer the panel model holds
// and encodes it here rather than anywhere near a desktop, because the honest
// picture is the one the firmware drew, not the one a window manager composited.
package board

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated/peripheral"
)

func registerBoardScreenshot(st *state.Store, s *session.Sim) {
	// board.screenshot: the board's display as a PNG under the node's work
	// directory. The path is returned so a caller can open it; the frame is
	// exactly what the controller holds, at the size it holds it.
	st.Handle("board.screenshot", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, fmt.Errorf("board.screenshot needs a node")
		}
		n, found := s.LiveEngine().NodeByName(name)
		if !found || n.Firmware == nil {
			return nil, fmt.Errorf("%s is not running", name)
		}
		sc, ok := n.Firmware.Backend.(interface {
			Screen() (int, int, int, bool, []byte, bool)
		})
		if !ok {
			return nil, fmt.Errorf("%s is not a board with a display", name)
		}
		width, height, bpp, on, bits, have := sc.Screen()
		if !have {
			return nil, fmt.Errorf("%s has drawn nothing yet", name)
		}
		img, err := frameToImage(width, height, bpp, bits)
		if err != nil {
			return nil, err
		}
		// NodeWorkDir maps the name to [a-zA-Z0-9_-] and the filename is a
		// constant, so this path is the node's own directory and nowhere else.
		path := filepath.Join(firmware.NodeWorkDir(name), "screen.png")
		if err := writePNG(path, img); err != nil {
			return nil, err
		}
		// And a copy where somebody asked for one.
		//
		// The node's own file is overwritten every call, which is right for a
		// script polling the screen and wrong for a person keeping a picture.
		// So the kept copy is a second write rather than a different first one,
		// and a script that never asks for one is unaffected.
		if to, _ := session.NamedField(p, "to"); to != "" {
			if err := writePNG(to, img); err != nil {
				return nil, err
			}
			path = to
		}
		return map[string]any{"node": name, "path": path,
			"width": width, "height": height, "bpp": bpp, "on": on}, nil
	})
}

// frameToImage turns a controller's framebuffer into an RGBA picture. A colour
// panel is RGB565 two bytes a pixel; a monochrome one is page-ordered bits, lit
// pixels drawn white on black so the picture reads the way the glass does.
func frameToImage(width, height, bpp int, bits []byte) (image.Image, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("board.screenshot: a %dx%d frame has no picture", width, height)
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	switch bpp {
	case 16:
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				r, g, b, ok := peripheral.RGB565At(bits, width, x, y)
				if !ok {
					r, g, b = 0, 0, 0
				}
				img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 0xFF})
			}
		}
	case 1:
		f := &peripheral.PanelFrame{Width: width, Height: height, BPP: 1, Bits: bits}
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				v := uint8(0)
				if f.Lit(x, y) {
					v = 0xFF
				}
				img.SetRGBA(x, y, color.RGBA{R: v, G: v, B: v, A: 0xFF})
			}
		}
	default:
		return nil, fmt.Errorf("board.screenshot: a %d-bit panel is not one this draws", bpp)
	}
	return img, nil
}

// writePNG puts one picture on the disk, saying which file failed when one
// does: "permission denied" without a path is a message nobody can act on.
//
// Written beside its place and moved there whole. The node's own picture is
// rewritten while a window reads it several times a second, and one caught
// half written showed as a broken image.
func writePNG(path string, img image.Image) error {
	if err := putPNG(path, img); err != nil {
		return fmt.Errorf("board.screenshot: %s: %w", path, err)
	}
	return nil
}

func putPNG(path string, img image.Image) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".screen-*.png")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }() // gone already once it has moved
	err = png.Encode(f, img)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Chmod(f.Name(), 0o644); err != nil { //nolint:gosec // a picture somebody saves is theirs to share
		return err
	}
	return os.Rename(f.Name(), path)
}
