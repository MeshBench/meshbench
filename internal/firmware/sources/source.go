package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// Kind is what a source is.
type Kind string

const (
	// KindGitHub is a GitHub repository's releases.
	KindGitHub Kind = "github"
	// KindFolder is a folder on this computer, a PlatformIO build folder
	// included, read each time it is asked about.
	KindFolder Kind = "folder"
	// KindPage is a publisher's own web page of downloads.
	KindPage Kind = "page"
)

// The sources that come listed.
const (
	Official = "meshcore"
	Native   = "meshbench"
)

// Source is one place firmware comes from.
type Source struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
	// Repo is owner/name for a GitHub source; Path the folder for a local one.
	Repo string `json:"repo,omitempty"`
	Path string `json:"path,omitempty"`
	// Page is the address of a publisher's own page of downloads.
	Page string `json:"page,omitempty"`
	// Note says what is different about it, in a few words.
	Note string `json:"note,omitempty"`
	// Listed marks the ones that come with MeshBench, which can be hidden but
	// not removed.
	Listed bool `json:"listed,omitempty"`
	// Pre includes pre-releases.
	Pre bool `json:"pre,omitempty"`
}

// Fetch asks the publisher what it has now. A folder is read where it is and
// has nothing to ask.
func (s Source) Fetch(ctx context.Context, h firmware.Doer) ([]Release, error) {
	if s.Kind == KindPage {
		return FetchPage(ctx, h, s.Page)
	}
	return Fetch(ctx, h, s.Repo)
}

// Listed is the places that publish MeshCore, or something that speaks it.
var Listed = []Source{
	{ID: Official, Name: "MeshCore", Kind: KindGitHub, Repo: "meshcore-dev/MeshCore", Note: "the official releases", Listed: true},
	{ID: Native, Name: "For this computer", Kind: KindGitHub, Repo: "MeshBench/meshcore-native", Note: "MeshCore built to run on this computer", Listed: true},
	{ID: "jhuebert", Name: "jhuebert", Kind: KindGitHub, Repo: "jhuebert/MeshCore", Note: "repeaters with filters and fleet commands, ESP-NOW and RS232 bridges", Listed: true},
	{ID: "easyskymesh", Name: "EasySkyMesh", Kind: KindGitHub, Repo: "IoTThinks/EasySkyMesh", Note: "power saving and sensors", Listed: true},
	{ID: "wadamesh", Name: "wadamesh", Kind: KindGitHub, Repo: "ALLFATHER-BV/wadamesh", Note: "touch-screen companion", Listed: true, Pre: true},
	{ID: "zephcore", Name: "ZephCore", Kind: KindGitHub, Repo: "liquidraver/ZephCore", Note: "MeshCore on Zephyr instead of Arduino", Listed: true},
	{ID: "mesh-rs", Name: "mesh-rs", Kind: KindPage, Page: "https://intemet.ee/meshcore/firmware.html", Note: "MeshCore written in Rust, from its own site", Listed: true},
}

// Store keeps the sources somebody added, in one file.
type Store struct{ Path string }

// List is the listed sources then the added ones.
func (s Store) List() ([]Source, error) {
	out := append([]Source(nil), Listed...)
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	var added []Source
	if err := json.Unmarshal(b, &added); err != nil {
		return nil, fmt.Errorf("firmware sources: %s: %w", s.Path, err)
	}
	return append(out, added...), nil
}

var repoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// Add puts a source on the list: a GitHub owner/name (a github.com address
// is read as one) or a folder on this computer. It refuses one already there.
func (s Store) Add(where, name string) (Source, error) {
	where = strings.TrimSpace(where)
	src := Source{Name: strings.TrimSpace(name)}
	if r := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(where, "https://"), "github.com/"), "/"); repoPattern.MatchString(r) && !strings.HasPrefix(where, "/") && !strings.HasPrefix(where, ".") {
		src.Kind, src.Repo = KindGitHub, r
		src.ID = strings.ToLower(strings.ReplaceAll(r, "/", "-"))
	} else {
		fi, err := os.Stat(where)
		if err != nil {
			return Source{}, fmt.Errorf("%s is neither a GitHub owner/name nor a folder on this computer", where)
		}
		if !fi.IsDir() {
			return Source{}, fmt.Errorf("%s is a file: import a single build from the firmware library instead", where)
		}
		abs, _ := filepath.Abs(where)
		src.Kind, src.Path = KindFolder, abs
		src.ID = "folder-" + strings.ToLower(strings.Trim(regexp.MustCompile(`[^A-Za-z0-9]+`).ReplaceAllString(filepath.Base(abs), "-"), "-"))
	}
	if src.Name == "" {
		src.Name = map[Kind]string{KindGitHub: src.Repo, KindFolder: filepath.Base(src.Path)}[src.Kind]
	}
	all, err := s.List()
	if err != nil {
		return Source{}, err
	}
	var added []Source
	for _, x := range all {
		if x.ID == src.ID || (x.Repo != "" && strings.EqualFold(x.Repo, src.Repo)) || (x.Path != "" && x.Path == src.Path) {
			return Source{}, fmt.Errorf("%s is already a source, as %s", where, x.Name)
		}
		if !x.Listed {
			added = append(added, x)
		}
	}
	return src, s.save(append(added, src))
}

// Remove takes an added source off the list; a listed one stays.
func (s Store) Remove(id string) error {
	all, err := s.List()
	if err != nil {
		return err
	}
	var added []Source
	found := false
	for _, x := range all {
		if x.ID == id && x.Listed {
			return fmt.Errorf("%s comes with MeshBench and stays on the list", x.Name)
		}
		if x.ID == id {
			found = true
			continue
		}
		if !x.Listed {
			added = append(added, x)
		}
	}
	if !found {
		return fmt.Errorf("no source called %s", id)
	}
	return s.save(added)
}

func (s Store) save(added []Source) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(added, "", "  ")
	return os.WriteFile(s.Path, b, 0o644)
}
