package main

import (
	"strings"
	"testing"
)

// Flashing a board is asked for in these words, and the answer has to be the
// place that does it: only the raw actions behind it used to come up.
func TestSearchFindsWhereABoardIsFlashed(t *testing.T) {
	b := &Bridge{}
	for _, q := range []string{"flash a board", "flash", "web flasher", "usb driver", "com port", "blank board"} {
		found := false
		for _, h := range b.Search(q) {
			found = found || h.Kind == "place" && h.ID == "blank"
		}
		if !found {
			t.Errorf("searching %q does not offer the blank board", q)
		}
	}
}

func TestAnActionsNameReadsAsWords(t *testing.T) {
	for _, name := range []string{"usb.blank.boards", "console.set_name"} {
		if got := title(name); strings.ContainsAny(got, "._") {
			t.Errorf("%s is shown as %q", name, got)
		}
	}
}

// The exact words come before a place that only mentions one of them.
func TestTheExactWordsComeFirst(t *testing.T) {
	if hits := (&Bridge{}).Search("flash a board"); len(hits) == 0 || hits[0].ID != "blank" {
		t.Errorf("flash a board answers %+v first", hits)
	}
}
