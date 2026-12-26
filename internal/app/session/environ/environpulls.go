package environ

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// databases are the building sources by the word a fetch takes, with the name
// a person knows each by.
var databases = map[string]string{
	"merged":    "Microsoft and OpenStreetMap",
	"osm":       "OpenStreetMap",
	"microsoft": "Microsoft",
}

// pullsOnDisk is every building download on this computer, those fetched for
// these nodes first and then the newest: the folder's own name is a hash, and
// says nothing about where its buildings are.
//
// No cache directory and no pulls yet are both an empty list, not an error:
// the honest answer is "nothing downloaded".
func pullsOnDisk(nodes []scenario.Node) []map[string]any {
	cache, err := os.UserCacheDir()
	if err != nil {
		return []map[string]any{}
	}
	root := filepath.Join(cache, "meshbench", "environment")
	entries, _ := os.ReadDir(root)
	pulls := []map[string]any{}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		source, _, _ := strings.Cut(e.Name(), "-")
		name := databases[source]
		if name == "" {
			name = e.Name()
		}
		pulls = append(pulls, map[string]any{"dir": dir, "source": name,
			"fetched": info.ModTime().UTC().Format(time.RFC3339), "covers": covers(dir, nodes)})
	}
	sort.SliceStable(pulls, func(i, j int) bool {
		if a, b := pulls[i]["covers"].(bool), pulls[j]["covers"].(bool); a != b {
			return a
		}
		return pulls[i]["fetched"].(string) > pulls[j]["fetched"].(string)
	})
	return pulls
}
