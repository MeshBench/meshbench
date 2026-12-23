package session

import (
	"testing"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// The T-Deck's touch layer is mounted a quarter turn from its screen, so a
// press on the picture has to be turned before the firmware is told of it.
func TestAPressOnThePictureReachesTheSamePlaceOnThePanel(t *testing.T) {
	// Put on its board from the bench, a node names it only in its build.
	deck := scenario.Node{Name: "Deck"}
	deck.Firmware.Board = "LilyGo_TDeck"
	s := &Sim{nodes: []scenario.Node{deck, {Name: "Stick", Board: "Heltec_v3"}}}
	b, err := hw.BoardByName("LilyGo_TDeck")
	if err != nil {
		t.Fatal(err)
	}
	w, h := b.Hardware.Screen.WidthPx, b.Hardware.Screen.HeightPx
	x, y, err := s.panelPoint("Deck", 10, 20)
	if err != nil {
		t.Fatal(err)
	}
	if x != h-1-20 || y != 10 {
		t.Errorf("10,20 on the picture went to %d,%d on the panel", x, y)
	}
	if _, _, err := s.panelPoint("Deck", w, 0); err == nil {
		t.Error("a point off the screen was taken")
	}
	if _, _, err := s.panelPoint("Stick", 1, 1); err == nil {
		t.Error("a board with no touch panel was touched")
	}
	if s.isAButton("Deck", 0) != nil || s.isAButton("Deck", 21) == nil {
		t.Error("the T-Deck's buttons are not the ones its profile names")
	}
}

func TestABoardProfileSaysWhatCanBeTouchedAndTypedOn(t *testing.T) {
	for name, want := range map[string]bool{"LilyGo_TDeck": true, "Heltec_v3": false} {
		b, err := hw.BoardByName(name)
		if err != nil {
			t.Fatal(err)
		}
		p := boardProfile(b)
		if p["touch"] != want || p["keyboard"] != want {
			t.Errorf("%s: touch %v, keyboard %v; want %v", name, p["touch"], p["keyboard"], want)
		}
	}
}
