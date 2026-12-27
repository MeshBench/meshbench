package main

import (
	"encoding/base64"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// OpenWindow puts one node, or its output log, in a window of its own, for
// a second screen. It is the same page, told by its address to draw only
// that node; asking twice brings the first one forward rather than opening
// another.
func (b *Bridge) OpenWindow(node, show string) Result { return b.openWindowAt(node, show, "") }

// openWindowAt is OpenWindow on a named tab of the node, for the classic
// node.window, which names one.
func (b *Bridge) openWindowAt(node, show, tab string) Result {
	if show != "output" {
		show = "node"
	}
	title := node
	if show == "output" {
		title += " · output"
	}
	return b.openSolo(show+":"+node, title, "/?show="+show+"&node="+url.QueryEscape(node)+"&tab="+url.QueryEscape(tab), tab)
}

// OpenBenchNode is OpenWindow for a node on the Breadboard, which is another
// session: the same name can be on both, so its window says which.
func (b *Bridge) OpenBenchNode(node, show string) Result {
	if show != "output" {
		show = "node"
	}
	title := node + " · breadboard"
	if show == "output" {
		title = node + " · breadboard output"
	}
	return b.openSolo("bench-"+show+":"+node, title, "/?show=bench-"+show+"&node="+url.QueryEscape(node), "")
}

// dockTabs are the tabs under the map, each of which can have a window.
var dockTabs = []string{"Timeline", "Events", "Packet", "Log", "Nodes", "Scoreboard", "Checks"}

// OpenDock puts one of the tabs under the map in a window of its own.
func (b *Bridge) OpenDock(tab string) Result { return b.openDock(tab, false) }

// OpenBenchDock is OpenDock for the run on the Breadboard.
func (b *Bridge) OpenBenchDock(tab string) Result { return b.openDock(tab, true) }

func (b *Bridge) openDock(tab string, bench bool) Result {
	for _, t := range dockTabs {
		if strings.EqualFold(t, tab) {
			if bench {
				return b.openSolo("bench-dock:"+t, t+" · breadboard", "/?show=bench-dock&tab="+url.QueryEscape(t), t)
			}
			return b.openSolo("dock:"+t, t, "/?show=dock&tab="+url.QueryEscape(t), t)
		}
	}
	return Result{Said: "no tab called " + tab + "; there is: " + strings.Join(dockTabs, ", ")}
}

// OpenMap puts the map in a window of its own. What is picked in either is
// picked in both, which the pages tell each other.
func (b *Bridge) OpenMap() Result { return b.openSolo("map:field", "Map", "/?show=map", "") }

// OpenItem puts one panel - the schedule, the live feed, an experiment - in a
// window of its own, as every classic panel could be. The page draws only
// that panel when its address names it.
func (b *Bridge) OpenItem(mode, item, title string) Result {
	return b.openSolo("item:"+mode+"/"+item, title, "/?show=item&mode="+url.QueryEscape(mode)+"&item="+url.QueryEscape(item), "")
}

// soloPrefixes name every window opened beside the main one, which has none.
var soloPrefixes = []string{"node:", "output:", "item:", "bench-node:", "bench-output:", "bench-dock:", "dock:", "map:"}

func isSolo(name string) bool {
	for _, p := range soloPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// openSolo opens a window beside the main one, or brings forward the one
// already open under that name rather than opening another.
func (b *Bridge) openSolo(name, title, addr, tab string) Result {
	if b.app == nil {
		return Result{Said: "windows are only opened by the desktop app"}
	}
	if w, ok := b.app.Window.GetByName(name); ok {
		w.Show()
		w.Focus()
		if tab != "" {
			w.ExecJS("window.mbTab && window.mbTab(" + strconv.Quote(tab) + ")")
		}
		return Result{OK: true, Said: title + " is already in its own window"}
	}
	b.newSide(SideWindow{Name: name, Title: title, Addr: addr}.sized())
	return Result{OK: true, Said: "Opened " + title + " in its own window"}
}

// Gather brings every MeshBench window to the front.
func (b *Bridge) Gather() Result {
	if b.app == nil {
		return Result{Said: "windows are only opened by the desktop app"}
	}
	ws := b.app.Window.GetAll()
	for _, w := range ws {
		w.Show()
		w.Focus()
	}
	return Result{OK: true, Said: "Brought every window forward"}
}

// DockAll closes every window opened beside the main one. Nothing is lost:
// each showed a panel or a node the main window still has.
func (b *Bridge) DockAll() Result {
	if b.app == nil {
		return Result{Said: "windows are only opened by the desktop app"}
	}
	n := 0
	for _, w := range b.app.Window.GetAll() {
		if isSolo(w.Name()) {
			w.Close()
			n++
		}
	}
	if n == 0 {
		return Result{OK: true, Said: "Everything is already in the main window"}
	}
	return Result{OK: true, Said: "Closed " + strconv.Itoa(n) + " windows; what they showed is in the main one"}
}

// keepAboveNow is the session's preference: ui.keep_above owns it, saves it
// and defaults it to on, so a script and the window agree on it.
func (b *Bridge) keepAboveNow() bool {
	s := b.snap()
	return s == nil || s.KeepAbove
}

// setAbove sets the side windows already open to the preference. The
// refresh calls it, off its lock, when the preference changed.
func (b *Bridge) setAbove(on bool) {
	for _, w := range b.app.Window.GetAll() {
		if isSolo(w.Name()) {
			w.SetAlwaysOnTop(on)
		}
	}
}

// ShowFolder opens the folder holding a file in the desktop's file manager,
// for the log a bug report wants.
func (b *Bridge) ShowFolder(path string) Result {
	if b.app == nil || path == "" {
		return Result{Said: "nothing to show"}
	}
	if err := b.app.Browser.OpenFile(filepath.Dir(path)); err != nil {
		return Result{Said: "could not open the folder: " + err.Error()}
	}
	return Result{OK: true, Said: "Opened " + filepath.Dir(path)}
}

// ImageData is a PNG on disk as a data URL, for a board's screenshot to be
// shown where the page cannot read the file itself. Only PNGs, and only small
// ones: it is for a board's display, not a way to read any file.
func (b *Bridge) ImageData(path string) string {
	if !strings.EqualFold(filepath.Ext(path), ".png") {
		return ""
	}
	if st, err := os.Stat(path); err != nil || st.Size() > 4<<20 {
		return ""
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
}
