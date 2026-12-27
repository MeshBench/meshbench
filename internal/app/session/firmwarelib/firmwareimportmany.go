package firmwarelib

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// imported is one file's outcome: stored under a version, or refused with
// why, and the nodes it was pinned to.
type imported struct {
	File    string   `json:"file"`
	Version string   `json:"version,omitempty"`
	Board   string   `json:"board"`
	Role    string   `json:"role,omitempty"`
	Why     string   `json:"why,omitempty"`
	Pinned  []string `json:"pinned"`
}

// registerFirmwareImportMany is the bulk import. It runs off the store,
// because it is firmware.inspect, firmware.import and firmware.set in turn,
// and each of those is a verb on it: the table a script dry-runs with is the
// same answer this acts on, and an import here is the import of one file.
func registerFirmwareImportMany(st *state.Store) {
	st.HandleOutside("firmware.import_many", func(ctx context.Context, p any) (any, error) {
		m, _ := p.(map[string]any)
		items, _ := m["items"].([]any)
		if len(items) == 0 {
			return nil, session.BadParams("firmware.import_many needs items: each a path, with the board, role and label firmware.inspect answered or you chose")
		}
		pin, _ := m["pin"].(bool)
		apply, _ := m["apply"].(bool)
		watch, _ := m["watch"].(bool)
		v, err := st.Do(ctx, "firmware.inspect", map[string]any{"items": items})
		if err != nil {
			return nil, err
		}
		rows, _ := v.(map[string]any)["rows"].([]browseRow)
		out := make([]imported, 0, len(rows))
		done := 0
		for _, r := range rows {
			res := importRow(ctx, st, r, pin, apply, watch)
			if res.Version != "" {
				done++
			}
			out = append(out, res)
		}
		return map[string]any{"imported": done, "refused": len(out) - done, "rows": out}, nil
	})
}

func importRow(ctx context.Context, st *state.Store, r browseRow, pin, apply, watch bool) imported {
	res := imported{File: r.File, Board: r.Board, Role: r.Role, Pinned: []string{}}
	if !r.Runs {
		res.Why = r.Why
		return res
	}
	path := r.Path
	if r.Facts.Converted() {
		dir, err := os.MkdirTemp("", "meshbench-import-")
		if err != nil {
			res.Why = err.Error()
			return res
		}
		defer func() { _ = os.RemoveAll(dir) }()
		path = filepath.Join(dir, strings.TrimSuffix(r.File, filepath.Ext(r.File))+".uf2")
		if err := emulated.WriteBoardUF2(r.Path, path); err != nil {
			res.Why = err.Error()
			return res
		}
	}
	params := map[string]any{"path": path, "role": r.Role, "label": r.Label, "source": r.Path}
	if r.Board != "" {
		params["board"] = r.Board
	}
	v, err := st.Do(ctx, "firmware.import", params)
	if err != nil {
		res.Why = err.Error()
		return res
	}
	res.Version, _ = v.(map[string]any)["version"].(string)
	if watch {
		w := map[string]any{"version": res.Version, "role": r.Role, "board": r.Board, "on": true}
		if _, err := st.Do(ctx, "firmware.watch", w); err != nil {
			res.Why = "imported, but not watched: " + err.Error()
		}
	}
	if !pin {
		return res
	}
	for _, n := range r.Nodes {
		set := map[string]any{"version": res.Version, "node": n, "board": r.Board, "apply": apply}
		if _, err := st.Do(ctx, "firmware.set", set); err != nil {
			res.Why = fmt.Sprintf("imported, but pinning %s failed: %v", n, err)
			return res
		}
		res.Pinned = append(res.Pinned, n)
	}
	return res
}

// wholeFlash is the file to import for a chosen one: itself, or where it is an
// ESP32 application with its build's other parts beside it, the flash they
// make together, written aside until done is called.
func wholeFlash(path, board string) (file string, done func(), err error) {
	if board == "" || !emulated.InspectFile(path).Joined {
		return path, func() {}, nil
	}
	dir, err := os.MkdirTemp("", "meshbench-import-")
	if err != nil {
		return "", nil, err
	}
	done = func() { _ = os.RemoveAll(dir) }
	file = filepath.Join(dir, filepath.Base(path))
	if err := emulated.WriteJoined(path, file); err != nil {
		done()
		return "", nil, err
	}
	return file, done, nil
}

// unpackedUpdate is the application inside an nRF52 update package, as a UF2 a
// board can start from, or the file itself where it is not a package. done
// removes what it made.
func unpackedUpdate(path string) (file string, done func(), err error) {
	if !strings.EqualFold(filepath.Ext(path), ".zip") {
		return path, func() {}, nil
	}
	dir, err := os.MkdirTemp("", "meshbench-update-")
	if err != nil {
		return "", nil, err
	}
	done = func() { _ = os.RemoveAll(dir) }
	file = filepath.Join(dir, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+".uf2")
	if err := emulated.WriteUpdateApplication(path, file); err != nil {
		done()
		return "", nil, err
	}
	return file, done, nil
}
