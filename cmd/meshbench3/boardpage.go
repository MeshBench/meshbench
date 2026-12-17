package main

import (
	"net/url"
)

// OpenBoardPage opens a board's own web page, which the workbench forwards to
// a port on this computer, in the desktop's browser. Only an address on this
// computer is opened: the page hands over what wifi.state said, and the
// bridge is not a way for anything to open an arbitrary site.
func (b *Bridge) OpenBoardPage(page string) Result {
	u, err := url.Parse(page)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" {
		return Result{Said: page + " is not a board's page on this computer"}
	}
	if b.app == nil {
		return Result{Said: "no window to open it from"}
	}
	if err := b.app.Browser.OpenURL(u.String()); err != nil {
		return Result{Said: "could not open the board's page: " + err.Error()}
	}
	return Result{OK: true, Said: "Opened the board's page in your browser"}
}
