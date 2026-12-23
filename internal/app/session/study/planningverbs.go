// Planning, coverage, and saving what you have.
//
// The old workbench answered three planning questions - bridge two areas,
// cover a gap, survive a failure - and the Gio build had the panel with the
// results table and no way to ask any of them.
package study

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/fixture"
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/environ"
	"github.com/MeshBench/meshbench/internal/study/coverage"
)

func registerPlanningVerbs(st *state.Store, s *session.Sim) {
	st.Handle("coverage.start", func(w *state.World, p any) (any, error) {
		mode, _ := session.StringField(p, "mode")
		if mode == "" {
			mode = "best"
		}
		switch mode {
		case "best", "best-server", "gaps", "redundancy":
		case "node":
			for _, n := range w.Nodes {
				if n.Selected {
					return st.Do(context.Background(), "coverage.compute", n.Name)
				}
			}
			return nil, fmt.Errorf("select a node first")
		default:
			return nil, fmt.Errorf("no coverage mode %q; there is best, gaps, redundancy and node", mode)
		}
		// The ground before the rasters. Gaps and redundancy are read as
		// answers about where to put the next mast, and over free space every
		// one of them is somewhere a hill would have made pointless.
		under := s.GroundUnder(s.Nodes())
		if err := session.StudyGround(w, "coverage.start", under); err != nil {
			return nil, err
		}
		// The network-wide rasters are the same computation from every node,
		// combined differently. Rasterising 311 of them takes minutes, so this
		// runs as a job and reports rather than blocking the store.
		id := "coverage-" + mode
		w.Jobs = append(w.Jobs, state.Job{
			ID: id, What: "coverage: " + mode, Total: len(w.Nodes)})
		names := make([]string, 0, len(w.Nodes))
		for _, n := range w.Nodes {
			names = append(names, n.Name)
		}
		// One shared grid for every node: rasters over per-node boxes do not
		// share ground, and Combine rightly refuses them - which is why this
		// job could never finish on a spread-out network before.
		south, north, west, east, gw, gh, boxErr := mapBox(s.Nodes(), coverageCells(s))
		if boxErr != nil {
			return nil, boxErr
		}
		env := s.Environment()
		byName := make(map[string]int, len(s.Nodes()))
		for i := range s.Nodes() {
			byName[s.Nodes()[i].Name] = i
		}
		go func() {
			// One index over every building the rays could cross, for the job.
			var built *environ.PathIndex
			if env != nil {
				built = environ.NewPathIndex(env, s.TerrainCached(), south-0.05, west-0.05, north+0.05, east+0.05)
			}
			rasters := make([]*coverage.Raster, 0, len(names))
			for i, name := range names {
				ni, ok := byName[name]
				if !ok {
					continue
				}
				r, err := rasterOnBox(s, context.Background(), s.Nodes()[ni],
					south, north, west, east, gw, gh, built)
				if err == nil && r != nil {
					rasters = append(rasters, r)
				}
				if i%10 == 0 {
					_, _ = st.Do(context.Background(), "job.progress", state.Job{
						ID: id, What: "coverage: " + mode, Done: i, Total: len(names)})
				}
			}
			combined, err := coverage.Combine(rasters)
			if err != nil {
				_, _ = st.Do(context.Background(), "coverage.failed", err.Error())
				return
			}
			_, _ = st.Do(context.Background(), "coverage.combined",
				map[string]any{"mode": mode, "combined": combined})
		}()
		return map[string]any{"mode": mode, "nodes": len(w.Nodes), "started": true,
			"ground": under.Map()}, nil
	})

	st.Handle("project.save", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "name")
		if name == "" {
			return nil, fmt.Errorf("project.save needs a name")
		}
		dir, err := projectsDir()
		if err != nil {
			return nil, err
		}
		// A name, not a path. It is joined onto the projects directory and then
		// written to, so "../../.bashrc" was a write anywhere the workbench can
		// reach, spelled as saving a project - and the caller who typed a path
		// by mistake would have been told it saved.
		if !usableAsProjectName(name) {
			return nil, session.BadParams(
				"project.save: %q is a path, not a project name - projects are "+
					"saved into %s and are named without separators", name, dir)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, notWritten(filepath.Dir(dir), err)
		}
		path := filepath.Join(dir, name+".json")
		if err := writeNetwork(path, w, s); err != nil {
			return nil, notWritten(dir, err)
		}
		w.Say("saved " + name)
		return map[string]any{"saved": name, "path": path, "nodes": len(s.Nodes())}, nil
	})

	// The window's own copy, kept while there are changes nobody has saved. It
	// says nothing, changes no name and takes a path, which project.save must
	// not: a person never types this one.
	st.HandleInternal("project.copy", func(w *state.World, p any) (any, error) {
		path, _ := session.StringField(p, "path")
		if !filepath.IsAbs(path) {
			return nil, session.BadParams("project.copy needs the full path to write to")
		}
		if err := writeNetwork(path, w, s); err != nil {
			return nil, notWritten(filepath.Dir(path), err)
		}
		return map[string]any{"path": path}, nil
	})

	// What can be opened, which is two different things kept apart rather than
	// merged: the networks this user saved, and the ones that shipped.
	//
	// A machine that has never run MeshBench has saved none, and the first
	// instruction anybody is given is to open fixture-fife-strict. Reading
	// only the user's own directory answered that with an empty list and no
	// error - correct about a directory nobody had written to, and a dead end
	// at step one. The shipped set is not copied into that directory to fix
	// it: a copy would look like the user's own file, and a later release
	// could then only correct it by overwriting an edit.
	st.Handle("project.list", func(_ *state.World, _ any) (any, error) {
		dir, err := projectsDir()
		if err != nil {
			return nil, err
		}
		names, err := savedProjects(dir)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"projects": names, "dir": dir, "fixtures": fixture.Shipped(),
		}, nil
	})
}

// savedProjects is what project.save has written, by name.
//
// A directory that is not there yet is no projects rather than an error: it is
// made on the first save, so its absence is the first-run case.
func savedProjects(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	names := []string{}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".json") {
			names = append(names, strings.TrimSuffix(e.Name(), ".json"))
		}
	}
	sort.Strings(names)
	return names, nil
}

// coverage.combined lands the network-wide answer.
func registerCoverageCombined(st *state.Store, s *session.Sim) {
	st.HandleInternal("coverage.combined", func(w *state.World, p any) (any, error) {
		m, ok := p.(map[string]any)
		if !ok {
			return nil, session.WrongCallback("coverage.combined")
		}
		c, _ := m["combined"].(*coverage.Combined)
		mode, _ := m["mode"].(string)
		if c == nil {
			return nil, fmt.Errorf("no combined coverage")
		}
		gaps, known := c.GapCells()
		out := map[string]any{
			"mode": mode, "gap_cells": gaps, "known_cells": known,
			"redundancy":              c.Redundancy(),
			"single_point_of_failure": c.SinglePointOfFailure(),
		}
		w.Jobs = session.FinishJob(w.Jobs, "coverage-"+mode)
		switch mode {
		case "gaps":
			w.Say(fmt.Sprintf("%d of %d cells reach nobody", gaps, known))
		case "redundancy":
			w.Say(fmt.Sprintf("%.1f servers per covered cell; %d cells depend on one",
				c.Redundancy(), c.SinglePointOfFailure()))
		default:
			w.Say(fmt.Sprintf("coverage combined over %d cells", known))
		}
		return out, nil
	})
}

// usableAsProjectName reports whether a name stays inside the projects
// directory when it is joined onto it.
//
// Both separators are refused, not only this platform's: a fixture written on
// Windows travels, and a backslash that means nothing here is a directory
// there.
func usableAsProjectName(name string) bool {
	if strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
		return false
	}
	return name == filepath.Base(name)
}

func projectsDir() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, "meshbench", "projects"), nil
}

// notWritten is why a folder would not take a file, in words.
func notWritten(dir string, err error) error {
	switch {
	case plain.DiskFull(err):
		return fmt.Errorf("the disk %s is on is full; make some room, or save it somewhere else", dir)
	case errors.Is(err, fs.ErrPermission) || strings.Contains(err.Error(), "read-only"):
		return fmt.Errorf("MeshBench is not allowed to write in %s; save it somewhere else", dir)
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("there is no folder %s", dir)
	}
	return err
}

// writeNetwork writes the whole study as the file project.open reads. The format
// number goes in every one, so that a build meeting it years from now can tell
// whether it understands the file or only recognises it. It lands under
// another name first: a kill halfway through leaves the last whole one.
func writeNetwork(path string, w *state.World, s *session.Sim) error {
	f := s.FixtureOf(w, strings.TrimSuffix(filepath.Base(path), ".json"))
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".part", b, 0o644); err != nil {
		_ = os.Remove(path + ".part")
		return err
	}
	return os.Rename(path+".part", path)
}
