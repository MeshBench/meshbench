package sources

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Edit is what to change about a source; a nil field stays as it is.
type Edit struct {
	Where, Name, Note *string
	Pre               *bool
}

// Edit changes a source, one that comes with MeshBench included, and answers
// it as it is now. Its id stays, because the builds fetched from it are filed
// under that.
func (s Store) Edit(id string, e Edit) (Source, error) {
	all, err := s.List()
	if err != nil {
		return Source{}, err
	}
	i := slices.IndexFunc(all, func(x Source) bool { return x.ID == id })
	if i < 0 {
		return Source{}, fmt.Errorf("no source called %s", id)
	}
	src := all[i]
	if e.Where != nil && strings.TrimSpace(*e.Where) != src.Where() {
		at, err := place(*e.Where)
		if err != nil {
			return Source{}, err
		}
		if at.Where() != src.Where() {
			if id == Official || id == Native {
				return Source{}, fmt.Errorf("the address of %s stays as it is, because its builds are filed as MeshCore's own: add another address as a source of its own", src.Name)
			}
			if err := alreadyThere(slices.Delete(slices.Clone(all), i, i+1), at, *e.Where); err != nil {
				return Source{}, err
			}
		}
		src.Kind, src.Repo, src.Path, src.Page = at.Kind, at.Repo, at.Path, at.Page
	}
	if e.Name != nil {
		if src.Name = strings.TrimSpace(*e.Name); src.Name == "" {
			src.Name = src.usualName()
		}
	}
	if e.Note != nil {
		src.Note = strings.TrimSpace(*e.Note)
	}
	if e.Pre != nil {
		src.Pre = *e.Pre
	}
	src.Changed = src.Listed && src != listedAs(id)
	all[i] = src
	return src, s.save(all)
}

// Reset puts a source that comes with MeshBench back as it came.
func (s Store) Reset(id string) (Source, error) {
	src := listedAs(id)
	if src.ID == "" {
		return Source{}, fmt.Errorf("%s did not come with MeshBench, so there is nothing to put it back to", id)
	}
	all, err := s.List()
	if err != nil {
		return Source{}, err
	}
	i := slices.IndexFunc(all, func(x Source) bool { return x.ID == id })
	all[i] = src
	return src, s.save(all)
}

// listedAs is a source as it comes with MeshBench, or an empty one.
func listedAs(id string) Source {
	for _, x := range Listed {
		if x.ID == id {
			return x
		}
	}
	return Source{}
}

// withChanges is the listed sources, each as somebody changed it, then the
// added ones.
func withChanges(listed, kept []Source) []Source {
	for _, k := range kept {
		i := slices.IndexFunc(listed, func(x Source) bool { return x.ID == k.ID })
		if i < 0 {
			k.Listed = false
			listed = append(listed, k)
			continue
		}
		k.Listed = true
		k.Changed = k != listed[i]
		listed[i] = k
	}
	return listed
}

// Where is the address a source is known by: its repository, page or folder.
func (s Source) Where() string {
	switch s.Kind {
	case KindGitHub:
		return s.Repo
	case KindPage:
		return s.Page
	}
	return s.Path
}

func (s Source) usualName() string {
	switch s.Kind {
	case KindGitHub:
		return s.Repo
	case KindPage:
		return host(s.Page)
	}
	return filepath.Base(s.Path)
}

var notID = regexp.MustCompile(`[^A-Za-z0-9]+`)

func (s Source) usualID() string {
	switch s.Kind {
	case KindGitHub:
		return strings.ToLower(strings.ReplaceAll(s.Repo, "/", "-"))
	case KindPage:
		return "page-" + strings.ToLower(strings.Trim(notID.ReplaceAllString(host(s.Page), "-"), "-"))
	}
	return "folder-" + strings.ToLower(strings.Trim(notID.ReplaceAllString(filepath.Base(s.Path), "-"), "-"))
}

func host(page string) string {
	_, rest, _ := strings.Cut(page, "://")
	h, _, _ := strings.Cut(rest, "/")
	return h
}

// alreadyThere refuses a place that is on the list, saying under what name.
func alreadyThere(all []Source, src Source, where string) error {
	for _, x := range all {
		if (src.ID != "" && x.ID == src.ID) || strings.EqualFold(x.Where(), src.Where()) {
			return fmt.Errorf("%s is already a source, as %s", where, x.Name)
		}
	}
	return nil
}
