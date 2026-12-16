package main

import (
	"encoding/base64"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// OpenWindow puts one node, or its output log, in a window of its own, for
// a second screen. It is the same page, told by its address to draw only
// that node; asking twice brings the first one forward rather than opening
// another.
func (b *Bridge) OpenWindow(node, show string) Result { return b.openWindowAt(node, show, "") }

// openWindowAt is OpenWindow on a named tab of the node, for the classic
// node.window, which names one.
func (b *Bridge) openWindowAt(node, show, tab string) Result {
	if b.app == nil {
		return Result{Said: "windows are only opened by the desktop app"}
	}
	if show != "output" {
		show = "node"
	}
	name := show + ":" + node
	if w, ok := b.app.Window.GetByName(name); ok {
		w.Show()
		w.Focus()
		if tab != "" {
			w.ExecJS("window.mbTab && window.mbTab(" + strconv.Quote(tab) + ")")
		}
		return Result{OK: true, Said: node + " is already in its own window"}
	}
	title := node
	if show == "output" {
		title += " · output"
	}
	b.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             name,
		Title:            title,
		Width:            520,
		Height:           760,
		MinWidth:         360,
		MinHeight:        400,
		BackgroundColour: application.NewRGB(11, 10, 18),
		URL:              "/?show=" + show + "&node=" + url.QueryEscape(node) + "&tab=" + url.QueryEscape(tab),
	})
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
