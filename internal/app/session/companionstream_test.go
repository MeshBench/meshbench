package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Connecting over Bluetooth worked and every message sent after it was lost:
// only the opening went over the link, and the rest was typed at the board's
// serial port, where a Bluetooth build has no companion.
func TestEveryCompanionFrameGoesWhereTheCompanionIs(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "Bridge.Type(compFrame(") {
			t.Errorf("%s types a companion frame at the serial port; use s.eng.CompanionStream", f)
		}
	}
}
