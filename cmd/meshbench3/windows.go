package main

import (
	"net/url"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// OpenWindow puts one node, or its output log, in a window of its own, for
// a second screen. It is the same page, told by its address to draw only
// that node; asking twice brings the first one forward rather than opening
// another.
func (b *Bridge) OpenWindow(node, show string) Result {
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
		URL:              "/?show=" + show + "&node=" + url.QueryEscape(node),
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
