package main

import "testing"

// Only a page on this computer is opened: the call is not a way to open an
// arbitrary site.
func TestOpenBoardPageRefusesAnythingOffThisComputer(t *testing.T) {
	b := &Bridge{}
	for _, page := range []string{"https://127.0.0.1:80/", "http://example.com/", "file:///etc/passwd", "http://192.168.4.1/", ":"} {
		if r := b.OpenBoardPage(page); r.OK {
			t.Errorf("%q was opened", page)
		}
	}
	if r := b.OpenBoardPage("http://127.0.0.1:4100/"); r.Said == "http://127.0.0.1:4100/ is not a board's page on this computer" {
		t.Error("a board's own page was refused")
	}
}
