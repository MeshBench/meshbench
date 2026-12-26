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

// pull is one building download on this computer.
type pull struct {
	Dir     string `json:"dir"`
	Source  string `json:"source"`
	Fetched string `json:"fetched"`
	// Covers is whether it was fetched for these nodes where they stand.
	Covers bool `json:"covers"`
}

// pullsOnDisk is every building download on this computer, those fetched for
// these nodes first and then the newest: the folder's own name is a hash, and
// says nothing about where its buildings are.
//
// No cache directory and no pulls yet are both an empty list, not an error:
// the honest answer is "nothing downloaded".
func pullsOnDisk(nodes []scenario.Node) []pull {
	cache, err := os.UserCacheDir()
	if err != nil {
		return []pull{}
	}
	root := filepath.Join(cache, "meshbench", "environment")
	entries, _ := os.ReadDir(root)
	pulls := []pull{}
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
		pulls = append(pulls, pull{Dir: dir, Source: name,
			Fetched: info.ModTime().UTC().Format(time.RFC3339), Covers: covers(dir, nodes)})
	}
	sort.SliceStable(pulls, func(i, j int) bool {
		if pulls[i].Covers != pulls[j].Covers {
			return pulls[i].Covers
		}
		return pulls[i].Fetched > pulls[j].Fetched
	})
	return pulls
}
