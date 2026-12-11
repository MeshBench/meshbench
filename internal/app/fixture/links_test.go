package fixture_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/fixture"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func writeBody(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "links.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const twoNodes = `"nodes":[{"Name":"Pole","Kind":"companion"},{"Name":"West Lomond","Kind":"simple-repeater"}]`

// Measured links load with the figure and the note they were saved with.
func TestLoadReadsPinnedLinks(t *testing.T) {
	f, err := fixture.Load(writeBody(t, `{"format":2,"name":"route",`+twoNodes+
		`,"links":[{"a":"Pole","b":"West Lomond","loss_db":145,"note":"status last_snr"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Links) != 1 || f.Links[0].LossDB != 145 || f.Links[0].Note != "status last_snr" {
		t.Fatalf("links read as %+v", f.Links)
	}
}

// A pin naming a node the fixture does not have is refused on load, with the
// file named, rather than never matching and leaving the modelled figure in
// place without a word.
func TestLoadRefusesAPinToAMissingNode(t *testing.T) {
	path := writeBody(t, `{"format":2,"name":"route",`+twoNodes+
		`,"links":[{"a":"Pole","b":"Lucklaw","loss_db":150}]}`)
	_, err := fixture.Load(path)
	if err == nil || !strings.Contains(err.Error(), `"Lucklaw"`) || !strings.Contains(err.Error(), path) {
		t.Fatalf("got %v, want a refusal naming Lucklaw and the file", err)
	}
}

// A fixture without pinned links is what format 1 always was, so it is
// written as 1 and an older build still opens it.
func TestOnlyAFixtureWithPinnedLinksIsWrittenAsFormat2(t *testing.T) {
	if got := fixture.FormatFor(nil); got != 1 {
		t.Errorf("no links: format %d, want 1", got)
	}
	if got := fixture.FormatFor([]scenario.PinnedLink{{A: "a", B: "b", LossDB: 120}}); got != fixture.Format {
		t.Errorf("with a link: format %d, want %d", got, fixture.Format)
	}
}
