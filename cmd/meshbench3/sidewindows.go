package main

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// SideWindow is a window opened beside the main one: what it shows, by the
// address its page reads, and where it stands. A saved arrangement keeps
// these, so putting one back opens the same windows in the same places.
type SideWindow struct {
	Name   string `json:"name"`
	Title  string `json:"title"`
	Addr   string `json:"addr"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	// Placed is whether X and Y are where it stood. A desktop that keeps
	// window positions to itself, as Wayland does, leaves it false, and the
	// window opens wherever that desktop puts one.
	Placed bool `json:"placed"`
	// kept is that the size is one measured from a window, not a kind's own.
	kept bool
}

// sized gives a window with no size the one its kind starts at: a node or a
// panel is tall and narrow, a table is wide and short, a map is a map.
func (w SideWindow) sized() SideWindow {
	if w.Width > 0 && w.Height > 0 {
		return w
	}
	w.Width, w.Height = 520, 760
	switch {
	case strings.HasPrefix(w.Name, "dock:"):
		w.Width, w.Height = 900, 420
	case strings.HasPrefix(w.Name, "map:"):
		w.Width, w.Height = 1100, 760
	}
	return w
}

// newSide opens one, and remembers what it shows for a saved arrangement.
func (b *Bridge) newSide(w SideWindow) {
	o := application.WebviewWindowOptions{
		Windows:          darkTitleBar,
		Name:             w.Name,
		Title:            w.Title,
		Width:            w.Width,
		Height:           w.Height,
		MinWidth:         360,
		MinHeight:        240,
		AlwaysOnTop:      b.keepAboveNow(),
		BackgroundColour: application.NewRGB(11, 10, 18),
		URL:              w.Addr,
	}
	if w.Placed {
		o.InitialPosition, o.X, o.Y = application.WindowXY, w.X, w.Y
	}
	b.mu.Lock()
	if b.sides == nil {
		b.sides = map[string]SideWindow{}
	}
	b.sides[w.Name] = w
	b.mu.Unlock()
	win := b.app.Window.NewWithOptions(o)
	if w.kept {
		// A window is made to a size inside its title bar on macOS and
		// measured outside it, so one kept and made again grew by the bar.
		win.SetSize(w.Width, w.Height)
	}
}

// sideWindows is every window open beside the main one, as it stands now.
func (b *Bridge) sideWindows() []SideWindow {
	out := []SideWindow{}
	if b.app == nil {
		return out
	}
	for _, w := range b.app.Window.GetAll() {
		b.mu.Lock()
		s, ok := b.sides[w.Name()]
		b.mu.Unlock()
		if !ok || !isSolo(w.Name()) {
			continue
		}
		if ww, h := w.Size(); ww > 0 && h > 0 {
			s.Width, s.Height = ww, h
		}
		s.X, s.Y = w.Position()
		s.Placed = s.X != 0 || s.Y != 0
		out = append(out, s)
	}
	return out
}

// arrangeWindows makes the windows beside the main one the ones a saved
// arrangement had: the rest are closed, and one already open is moved.
func (b *Bridge) arrangeWindows(want []SideWindow) {
	if b.app == nil {
		return
	}
	keep := map[string]bool{}
	for _, w := range want {
		keep[w.Name] = true
	}
	for _, w := range b.app.Window.GetAll() {
		if isSolo(w.Name()) && !keep[w.Name()] {
			w.Close()
		}
	}
	for _, w := range want {
		// The file is the user's to edit; only this app's own pages open.
		if !isSolo(w.Name) || !strings.HasPrefix(w.Addr, "/?show=") {
			continue
		}
		w.kept = w.Width > 0 && w.Height > 0
		w = w.sized()
		w.Placed = w.Placed && onAScreen(w, b.app.Screen.GetAll())
		open, ok := b.app.Window.GetByName(w.Name)
		if !ok {
			b.newSide(w)
			continue
		}
		open.SetSize(w.Width, w.Height)
		if w.Placed {
			open.SetPosition(w.X, w.Y)
		}
		open.Show()
	}
}

// onAScreen is whether enough of a window's top edge is on some screen to be
// taken hold of. One saved on a monitor since unplugged opens where the
// desktop puts it instead of where nobody can reach.
func onAScreen(w SideWindow, screens []*application.Screen) bool {
	const grip = 80
	for _, s := range screens {
		r := s.Bounds
		if w.X+w.Width-grip >= r.X && w.X+grip <= r.X+r.Width && w.Y >= r.Y && w.Y+grip/2 <= r.Y+r.Height {
			return true
		}
	}
	return false
}
