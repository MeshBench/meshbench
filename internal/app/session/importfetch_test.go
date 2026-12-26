package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
)

func TestAFileOfPlacesIsLookedAtThenBroughtInBesideWhatIsHere(t *testing.T) {
	s, do := openBlank(t, "Here")
	path := filepath.Join(t.TempDir(), "places.csv")
	if err := os.WriteFile(path, []byte("name,lat,lon\nHill,56.1,-3.1\nMill,56.2,-3.2\nNowhere,,\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := do("import.file", map[string]any{"path": path})
	if got["records"] != 3 || got["nodes"] != 2 {
		t.Fatalf("read %v", got)
	}
	if len(s.nodes) != 1 {
		t.Fatal("looking at a file changed the network")
	}
	do("import.commit", map[string]any{"strategy": "add"})
	if names := strings.Join(namesIn(s), " "); names != "Here Hill Mill" {
		t.Fatalf("the network is %s", names)
	}
	do("edit.undo", nil)
	if len(s.nodes) != 1 {
		t.Fatalf("undoing the import left %v", namesIn(s))
	}
}

func TestWhatANodePrintedIsWrittenWhole(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	s, do := openBlank(t, "Hill")
	to := filepath.Join(t.TempDir(), "hill.txt")
	if _, err := s.store.Do(t.Context(), "node.output_save", map[string]any{"node": "Hill", "to": to}); err == nil {
		t.Fatal("saved the output of a node that never ran")
	}
	path, _, err := outputFile(firmware.NodeWorkDir("Hill"), "serial", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("a line\n", 900)), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := do("node.output_save", map[string]any{"node": "Hill", "to": to}); got["lines"] != 900 {
		t.Fatalf("wrote %v", got)
	}
}

func TestEveryKindOfConnectionIsOneListByNode(t *testing.T) {
	s, do := openBlank(t, "B", "A")
	s.AddConnections(func() []Connection { return []Connection{{Node: "B", Over: "wifi", Attached: true}} })
	s.AddConnections(func() []Connection { return []Connection{{Node: "A", Over: "bluetooth", End: "bluetooth.disconnect"}} })
	got := do("connect.list", nil)["connections"].([]Connection)
	if len(got) != 2 || got[0].Node != "A" || got[1].Over != "wifi" {
		t.Fatalf("listed %v", got)
	}
	for over, ep := range map[string]state.Endpoint{"phone": {Kind: "ble"}, "tcp": {Kind: "tcp"}, "usb": {Kind: "usb"}} {
		if c := served(ep, "COM7"); c.Over != over || c.End != "bench.drop" {
			t.Fatalf("%s came out as %v", over, c)
		}
	}
}
