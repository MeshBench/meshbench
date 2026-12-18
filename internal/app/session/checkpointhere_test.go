package session

import (
	"os"
	"path/filepath"
	"testing"
)

// A checkpoint belongs to the network it was kept from. Fife strict's list
// offered trip-1, three nodes from somewhere else, as a way back.
func TestACheckpointIsHereOnlyOnItsOwnNetwork(t *testing.T) {
	dir := t.TempDir()
	write := func(n, body string) {
		if err := os.WriteFile(filepath.Join(dir, n+".json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("mine", `{"name":"mine","project":"fife-strict.json"}`)
	write("theirs", `{"name":"theirs","project":"trip.json"}`)
	write("old", `{"name":"old"}`)
	got := map[string]bool{}
	for _, r := range checkpointDetails(dir, []string{"mine", "theirs", "old"}, "fife-strict.json") {
		got[r["file"].(string)] = r["here"].(bool)
	}
	if !got["mine"] || got["theirs"] || got["old"] {
		t.Errorf("here: %v; want only mine", got)
	}
}
