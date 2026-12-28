// Planning, coverage, and saving what you have.
//
// The old workbench answered three planning questions - bridge two areas,
// cover a gap, survive a failure - and the Gio build had the panel with the
// results table and no way to ask any of them.
package study

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/diag/plain"

	"github.com/MeshBench/meshbench/internal/app/fixture"
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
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
		infra := infrastructure(s.Nodes())
		if len(infra) == 0 {
			return nil, fmt.Errorf("no repeaters or room servers to ask about")
		}
		under := s.GroundUnder(s.Nodes())
		if err := session.StudyGround(w, "coverage.start", under); err != nil {
			return nil, err
		}
		// The network-wide rasters are the same computation from every node,
		// combined differently. Rasterising 311 of them takes minutes, so this
		// runs as a job and reports rather than blocking the store.
		id := "coverage-" + mode
		// One shared grid for every node: rasters over per-node boxes do not
		// share ground, and Combine rightly refuses them - which is why this
		// job could never finish on a spread-out network before.
		south, north, west, east, _, _, boxErr := mapBox(s.Nodes(), coverageCells(s))
		if boxErr != nil {
			return nil, boxErr
		}
		south, north, west, east = roundStations(south, north, west, east, infra)
		gw, gh := gridFor(south, north, west, east, coverageCells(s))
		*lastRasterOf(s) = lastRaster{verb: "coverage.start", asked: p, box: [4]float64{south, north, west, east}, made: true}
		// Its own copy of the network: minutes later this one may have been
		// edited, or another opened in its place.
		study, stop := context.WithCancel(context.Background())
		w.StartJob(state.Job{
			ID: id, What: "coverage: " + mode, Total: len(infra) * gh, Cancel: stop})
		job := coverageJob{mode: mode, nodes: slices.Clone(infra), network: s.Network(), env: s.Environment(),
			ground: s.Terrain(), cached: s.TerrainCached(), excessLossDB: s.ExcessLossDB(),
			south: south, north: north, west: west, east: east, w: gw, h: gh}
		go func() {
			defer stop()
			runCoverage(study, st, job)
		}()
		return map[string]any{"mode": mode, "nodes": len(infra), "started": true,
			"ground": under.Map()}, nil
	})

	st.Handle("project.save", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "name")
		if name == "" {
			return nil, fmt.Errorf("project.save needs a name")
		}
		dir, err := fixture.ProjectsDir()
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
			return nil, plain.NotWritten(dir, err)
		}
		path := filepath.Join(dir, name+".json")
		if err := writeNetwork(path, w, s); err != nil {
			return nil, plain.NotWritten(path, err)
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
			return nil, plain.NotWritten(path, err)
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
		dir, err := fixture.ProjectsDir()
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
	st.Handle("coverage.totals", func(w *state.World, _ any) (any, error) {
		if w.Coverage == nil || w.Coverage.Totals == nil {
			return nil, fmt.Errorf("nothing to add up yet: draw the whole network or a planning question first")
		}
		return totalsAnswer(w.Coverage.Totals), nil
	})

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
		sum := totalsOf(c)
		out := totalsAnswer(sum)
		out["mode"] = mode
		w.Jobs = session.FinishJob(w.Jobs, "coverage-"+mode)
		switch mode {
		case "gaps":
			w.Say(fmt.Sprintf("nobody is reached on %.0f%% of the ground", shareOf(sum.GapCells, sum)))
		case "redundancy":
			w.Say(fmt.Sprintf("%.1f repeaters heard on average; %.0f%% of the ground depends on one",
				sum.Redundancy, shareOf(sum.SinglePoint, sum)))
		default:
			who, _ := m["of"].(string)
			if who == "" {
				who = "the whole network"
			}
			w.Say(fmt.Sprintf("%s reaches %.1f%% of the area drawn", who, 100-shareOf(sum.GapCells, sum)))
		}
		return out, nil
	})
}

func totalsAnswer(t *state.CoverageTotals) map[string]any {
	return map[string]any{"gap_cells": t.GapCells, "known_cells": t.KnownCells,
		"redundancy": t.Redundancy, "single_point_of_failure": t.SinglePoint,
		"gap_pct": shareOf(t.GapCells, t), "single_point_pct": shareOf(t.SinglePoint, t)}
}

// shareOf is some of the picture's cells as a percentage of those with ground
// to answer for, because a count of cells says how fine the picture is and
// not how much of the area it is.
func shareOf(cells int, t *state.CoverageTotals) float64 {
	if t.KnownCells == 0 {
		return 0
	}
	return 100 * float64(cells) / float64(t.KnownCells)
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
