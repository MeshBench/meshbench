package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// A module linked on one system only still ships, so the page has to name it.
func TestModulesOfEverySystemAreListed(t *testing.T) {
	lines, err := linkedModules("../..")
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(lines, "\n")
	for system, mod := range map[string]string{
		"every system": "github.com/wailsapp/wails/v3",
		"windows":      "github.com/saltosystems/winrt-go",
		"darwin":       "github.com/tinygo-org/cbgo",
	} {
		if !strings.Contains(all, mod+"\t") {
			t.Errorf("%s, linked on %s, is not listed", mod, system)
		}
	}
}

// The page's libraries are built into it, where the Go build graph cannot see.
func TestThePagesLibrariesAreNamed(t *testing.T) {
	var page struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	b, err := os.ReadFile("../../cmd/meshbench3/frontend/package.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &page); err != nil {
		t.Fatal(err)
	}
	cur, err := readCurated("../..")
	if err != nil {
		t.Fatal(err)
	}
	links := ""
	for _, e := range cur.Bundled {
		links += e.Name + " " + e.Link + "\n"
	}
	for name := range page.Dependencies {
		if !strings.Contains(links, name) {
			t.Errorf("%s is built into the page and not named in docs/licences.json", name)
		}
	}
}
