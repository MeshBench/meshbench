package firmwarelib

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/sources"
)

// sourcesState is what this session knows of the sources beyond what is on
// disk: which are being read now, and why the last read of each failed.
type sourcesState struct {
	reading map[string]bool
	failed  map[string]string
}

func sourcesOf(s *session.Sim) *sourcesState {
	return session.DomainState(s, "firmwaresources", func() *sourcesState {
		return &sourcesState{reading: map[string]bool{}, failed: map[string]string{}}
	})
}

// sourceStore is the file of sources somebody added.
func sourceStore() sources.Store {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return sources.Store{Path: filepath.Join(dir, "meshbench", "firmware-sources.json")}
}

// readCache is a published source's releases as last read, kept so the list
// works offline and costs its publisher nothing until somebody asks again.
type readCache struct {
	ReadAt   time.Time         `json:"read_at"`
	Releases []sources.Release `json:"releases"`
}

func cachePath(id string) string {
	return filepath.Join(firmware.DefaultCacheDir(), "sources", id+".json")
}

func loadRead(id string) (readCache, bool) {
	var c readCache
	b, err := os.ReadFile(cachePath(id))
	if err != nil || json.Unmarshal(b, &c) != nil {
		return readCache{}, false
	}
	return c, true
}

// buildsOf is one source's builds: a folder read now, any other as it
// was last read.
func buildsOf(src sources.Source) ([]sources.Build, time.Time, error) {
	bs, _, at, err := readBuilds(src)
	return bs, at, err
}

// readBuilds is buildsOf, and beside them the files whose names do not say
// what they are.
func readBuilds(src sources.Source) (bs, unread []sources.Build, at time.Time, err error) {
	if src.Kind == sources.KindFolder {
		bs, unread, err = sources.ReadFolder(src)
		return bs, unread, time.Now(), err
	}
	c, ok := loadRead(src.ID)
	if !ok {
		return nil, nil, time.Time{}, nil
	}
	bs, unread = sources.Read(src, c.Releases)
	return bs, unread, c.ReadAt, nil
}

// onDisk is where a build lands in the library once fetched, and whether it
// is there.
func onDisk(b sources.Build) bool {
	cache := firmware.DefaultCacheDir()
	if b.Runs == sources.RunsHere {
		_, err := os.Stat(filepath.Join(cache, "native", b.Label(), firmware.NativeBinaryName(b.LibraryRole())))
		return err == nil
	}
	ext := "." + b.Format
	for _, name := range []string{b.LibraryRole() + "@" + b.Label() + ext, b.LibraryRole() + "-" + b.Label() + ext} {
		if _, err := os.Stat(filepath.Join(cache, firmware.BoardDir, b.Device, name)); err == nil {
			return true
		}
	}
	return false
}

func registerFirmwareSources(st *state.Store, s *session.Sim) {
	st.Handle("firmware.sources", func(w *state.World, _ any) (any, error) {
		all, err := sourceStore().List()
		if err != nil {
			return nil, err
		}
		ss := sourcesOf(s)
		rows := make([]map[string]any, 0, len(all))
		for _, src := range all {
			bs, at, rerr := buildsOf(src)
			here := 0
			latest := ""
			for _, b := range bs {
				if b.Runs != sources.RunsFlashOnly {
					here++
				}
				if latest == "" {
					latest = b.Version
				}
			}
			why := ss.failed[src.ID]
			if rerr != nil {
				why = rerr.Error()
			}
			row := map[string]any{"id": src.ID, "name": src.Name, "kind": src.Kind, "repo": src.Repo, "path": src.Path, "page": src.Page,
				"note": src.Note, "listed": src.Listed, "changed": src.Changed, "pre": src.Pre, "builds": len(bs), "runs_here": here,
				"latest": latest, "reading": ss.reading[src.ID], "failed": why}
			if !at.IsZero() {
				row["read_at"] = at.UTC().Format(time.RFC3339)
			}
			rows = append(rows, row)
		}
		return map[string]any{"sources": rows, "count": len(rows)}, nil
	})

	st.Handle("firmware.source.add", func(w *state.World, p any) (any, error) {
		where, _ := session.StringField(p, "where")
		name, _ := session.StringField(p, "name")
		if where == "" {
			return nil, session.BadParams("firmware.source.add needs where: a GitHub owner/name, a web page or a folder")
		}
		src, err := sourceStore().Add(where, name)
		if err != nil {
			return nil, err
		}
		w.Say("added " + src.Name + " as a firmware source")
		// Added by name is asked about at once: the person has just said
		// where to look.
		if src.Kind != sources.KindFolder {
			checkSources(st, s, w, []sources.Source{src})
		}
		return map[string]any{"id": src.ID, "name": src.Name, "kind": src.Kind}, nil
	})

	st.Handle("firmware.source.remove", func(w *state.World, p any) (any, error) {
		id := session.PrimaryString(p, "source")
		if err := sourceStore().Remove(id); err != nil {
			return nil, err
		}
		_ = os.Remove(cachePath(id))
		w.Say("removed the firmware source " + id)
		return map[string]any{"removed": id}, nil
	})

	registerSourceEdit(st, s)
	registerSourceMatch(st)

	st.Handle("firmware.builds", func(w *state.World, p any) (any, error) {
		device, _ := session.StringField(p, "device")
		role, _ := session.StringField(p, "role")
		role = firmware.CanonicalRole(role)
		only, _ := session.StringField(p, "source")
		all, _ := session.BoolField(p, "flash_only")
		bs, err := filteredBuilds(device, role, only, all)
		if err != nil {
			return nil, err
		}
		rows := make([]map[string]any, 0, len(bs))
		for _, b := range bs {
			rows = append(rows, buildRow(b))
		}
		return map[string]any{"builds": rows, "count": len(rows)}, nil
	})

	registerSourceFetch(st, s)
}

// filteredBuilds is every source's builds for one device and role, newest
// first, those that run here before those that do not.
func filteredBuilds(device, role, only string, flashOnly bool) ([]sources.Build, error) {
	all, err := sourceStore().List()
	if err != nil {
		return nil, err
	}
	dev := sources.Device(device)
	if device != "" && dev == "" && device != "this computer" {
		return nil, fmt.Errorf("MeshBench has no board called %s", device)
	}
	var out []sources.Build
	for _, src := range all {
		if only != "" && src.ID != only {
			continue
		}
		bs, _, _ := buildsOf(src)
		for _, b := range bs {
			switch {
			case device == "this computer" && b.Runs != sources.RunsHere,
				device != "" && device != "this computer" && b.Device != dev,
				role != "" && b.Role != role,
				!flashOnly && b.Runs == sources.RunsFlashOnly:
				continue
			}
			out = append(out, b)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if (out[i].Runs == sources.RunsFlashOnly) != (out[j].Runs == sources.RunsFlashOnly) {
			return out[j].Runs == sources.RunsFlashOnly
		}
		return out[i].Released > out[j].Released
	})
	return out, nil
}

func buildRow(b sources.Build) map[string]any {
	return map[string]any{"source": b.Source, "board": b.Board, "device": b.Device, "role": b.Role,
		"variant": b.Variant, "filed_as": b.LibraryRole(), "version": b.Version, "label": b.Label(), "released": b.Released, "pre": b.Pre,
		"file": b.File, "bytes": b.Bytes, "sha256": b.SHA256, "format": b.Format, "merged": b.Merged,
		"runs": b.Runs, "why": b.Why, "on_disk": onDisk(b), "path": b.Path, "url": b.URL}
}
