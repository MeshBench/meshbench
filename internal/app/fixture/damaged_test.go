package fixture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A file that is not a network is said in the terms of somebody who picked it
// from a dialog, and never as the parser's own complaint alone.
func TestADamagedNetworkSaysWhatIsWrongWithIt(t *testing.T) {
	for name, c := range map[string]struct{ body, want string }{
		"empty.json":   {"", "is empty"},
		"cut.json":     {`{"format": 1, "nodes": [`, "cut short"},
		"picture.json": {"\x89PNG", "is not a MeshBench network"},
		"typo.json":    {`{"format": 1,, }`, "is damaged"},
	} {
		p := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(p, []byte(c.body), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := Load(p)
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), t.TempDir()) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}
