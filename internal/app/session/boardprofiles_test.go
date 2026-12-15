package session

import (
	"testing"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
)

// The SenseCAP Solar offers its four slots and its solar input; a Heltec V3
// offers one LiPo and no panel, because its charger has no input for one.
func TestABoardProfileSaysWhatPowerItTakes(t *testing.T) {
	for name, want := range map[string]struct {
		slots int
		solar bool
	}{"SenseCap_Solar": {4, true}, "Heltec_v3": {1, false}} {
		b, err := hw.BoardByName(name)
		if err != nil {
			t.Fatal(err)
		}
		sup, ok := boardProfile(b)["supply"].(map[string]any)
		if !ok {
			t.Fatalf("%s: no supply", name)
		}
		if sup["slots"] != want.slots || sup["solar"] != want.solar {
			t.Fatalf("%s: %v slots, solar %v; want %d, %v", name, sup["slots"], sup["solar"], want.slots, want.solar)
		}
	}
}
