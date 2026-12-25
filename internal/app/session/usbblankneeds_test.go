package session

import (
	"strings"
	"testing"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
)

// On a computer that has fetched nothing, a blank nRF52 says what it needs and
// how to get it, rather than that a flash image is missing.
func TestABlankBoardAsksForWhatItNeedsFirst(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("PATH", "")
	for _, v := range []string{"MESHBENCH_QEMU", "MESHBENCH_RENODE", "MESHBENCH_RADIO_LIB"} {
		t.Setenv(v, "")
	}
	b, err := hw.BoardByName("RAK_4631")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, n := range blankNeeds(b) {
		kinds[n.Kind] = true
		if n.Verb != "resource.fetch" || n.Params["name"] == "" || len(n.Nodes) == 0 {
			t.Errorf("%s cannot be fetched from the window: %+v", n.Name, n)
		}
	}
	if !kinds["emulator"] || !kinds["bootloader"] {
		t.Errorf("asked for %v, want its emulator and its bootloader", kinds)
	}
	if err := blankMissing(b); err == nil || !strings.Contains(err.Error(), "RAK 4631") || strings.Contains(err.Error(), "flash image") {
		t.Errorf("a script is told %v", err)
	}
}
