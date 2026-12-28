package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
	// Listed marks the ones that come with MeshBench, which can be changed but
	// not removed, and Changed one that has been.
	Listed  bool `json:"listed,omitempty"`
	Changed bool `json:"-"`
	// Pre includes pre-releases.
	Pre bool `json:"pre,omitempty"`
	// Matches and Needs are what somebody said its boards are, and what its
	// programs have to have.
	Matches []Match `json:"matches,omitempty"`
	Needs   []Need  `json:"needs,omitempty"`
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

// Store keeps the sources somebody added, and their changes to the listed
// ones, in one file.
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
	return withChanges(out, added), nil
}

var repoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// Add puts a source on the list. It refuses one already there.
func (s Store) Add(where, name string) (Source, error) {
	src, err := place(where)
	if err != nil {
		return Source{}, err
	}
	src.ID = src.usualID()
	if src.Name = strings.TrimSpace(name); src.Name == "" {
		src.Name = src.usualName()
	}
	all, err := s.List()
	if err != nil {
		return Source{}, err
	}
	if err := alreadyThere(all, src, where); err != nil {
		return Source{}, err
	}
	return src, s.save(append(all, src))
}

// place reads where firmware comes from: a GitHub owner/name (a github.com
// address is read as one), a publisher's own page, or a folder on this
// computer.
func place(where string) (Source, error) {
	where = strings.TrimSpace(where)
	var src Source
	repo, onGitHub := strings.CutPrefix(strings.TrimPrefix(where, "https://"), "github.com/")
	u, err := url.Parse(where)
	switch web := err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""; {
	case onGitHub || !web && !strings.HasPrefix(where, "."):
		// An address copied from a repository's releases page is that repository.
		parts := strings.SplitN(repo, "/", 3)
		if onGitHub && len(parts) == 3 {
			repo = parts[0] + "/" + parts[1]
		}
		if repoPattern.MatchString(repo) {
			src.Kind, src.Repo = KindGitHub, repo
			return src, nil
		}
	case web:
		src.Kind, src.Page = KindPage, where
		return src, nil
	}
	fi, err := os.Stat(where)
	if err != nil {
		return Source{}, fmt.Errorf("%s is not a GitHub owner/name, a web page or a folder on this computer", where)
	}
	if !fi.IsDir() {
		return Source{}, fmt.Errorf("%s is a file: import a single build from the firmware library instead", where)
	}
	abs, _ := filepath.Abs(where)
	src.Kind, src.Path = KindFolder, abs
	return src, nil
}

// Remove takes an added source off the list; a listed one stays.
func (s Store) Remove(id string) error {
	all, err := s.List()
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(x Source) bool { return x.ID == id })
	if i < 0 {
		return fmt.Errorf("no source called %s", id)
	}
	if all[i].Listed {
		return fmt.Errorf("%s comes with MeshBench and stays on the list", all[i].Name)
	}
	return s.save(slices.Delete(all, i, i+1))
}

// save writes what is not as MeshBench lists it.
func (s Store) save(all []Source) error {
	kept := []Source{}
	for _, x := range all {
		if !x.Listed || x.Changed {
			kept = append(kept, x)
		}
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(kept, "", "  ")
	return os.WriteFile(s.Path, b, 0o644)
}
