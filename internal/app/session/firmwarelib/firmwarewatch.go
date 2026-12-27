package firmwarelib

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// watchKey is where the poller's store sits on a Sim.
const watchKey = "firmwarelib.watch"

// watcher starts the poll once per session, the first time the library is
// filled, which every session does when it opens: a build marked to watch in
// an earlier session is watched again without anybody asking.
type watcher struct {
	st   *state.Store
	once sync.Once
	// took is the sum of the file this session last took for each build, by
	// the build's path. The library's own record is shared by every session
	// open on it - the map's and the Breadboard's - so the first to take a new
	// file moved it on, and the other's nodes were left on the old build.
	// Touched only from the store's goroutine.
	took map[string]string
}

func watcherOf(s *session.Sim) *watcher {
	return session.DomainState(s, watchKey, func() *watcher { return &watcher{took: map[string]string{}} })
}

func registerFirmwareWatch(st *state.Store, s *session.Sim) {
	wt := watcherOf(s)
	wt.st = st
	st.Handle("firmware.watch", func(w *state.World, p any) (any, error) {
		row, err := findBuildRow(w, s, p)
		if err != nil {
			return nil, err
		}
		on := true
		if m, ok := p.(map[string]any); ok {
			if v, ok := m["on"].(bool); ok {
				on = v
			}
		}
		set := firmware.LoadBuildSettings(row.Path)
		if set.Source == "" {
			return nil, session.BadParams("%s was not imported from a file on this computer, so there is nothing to watch", row.Version)
		}
		if _, err := os.Stat(set.Source); on && err != nil {
			return nil, fmt.Errorf("%s came from %s, which is not there any more", row.Version, set.Source)
		}
		set.Watch = on
		if err := firmware.SaveBuildSettings(row.Path, set); err != nil {
			return nil, err
		}
		fillLibrary(s, w)
		return map[string]any{"version": row.Version, "board": row.Board, "source": set.Source, "watching": on}, nil
	})
	st.Handle("firmware.watching", func(w *state.World, _ any) (any, error) {
		if len(w.Library) == 0 {
			fillLibrary(s, w)
		}
		out := []map[string]any{}
		for _, r := range w.Library {
			if !r.OnDisk || !r.Settings.Watch {
				continue
			}
			if _, ok := wt.took[r.Path]; !ok {
				wt.took[r.Path] = r.Settings.SourceSum
			}
			out = append(out, map[string]any{
				"version": r.Version, "role": r.Role, "board": r.Board,
				"source": r.Settings.Source, "source_sum": wt.took[r.Path],
			})
		}
		return map[string]any{"builds": out, "count": len(out)}, nil
	})
	st.Handle("firmware.reload", func(w *state.World, p any) (any, error) {
		return reload(st, s, w, p)
	})
}

// startWatching begins the poll, once.
func startWatching(s *session.Sim) {
	wt := watcherOf(s)
	if wt.st == nil {
		return
	}
	wt.once.Do(func() { go poll(wt.st) })
}

// reload takes a build again from the file it came from, as an import would,
// and restarts every running node on it. The new file is judged as an import
// judges it first, so a build that no longer fits its board stays as it was.
func reload(st *state.Store, s *session.Sim, w *state.World, p any) (any, error) {
	row, err := findBuildRow(w, s, p)
	if err != nil {
		return nil, err
	}
	set := firmware.LoadBuildSettings(row.Path)
	if set.Source == "" {
		return nil, session.BadParams("%s was not imported from a file on this computer, so there is nothing to take again", row.Version)
	}
	f := emulated.InspectFile(set.Source)
	if why := whyNot(f, row.Board, row.Role); why != "" {
		return nil, fmt.Errorf("%s changed and is no longer a build for %s: %s", set.Source, boardOrHost(row.Board), why)
	}
	if err := replaceBuild(set.Source, row.Path, f, row.Board == ""); err != nil {
		return nil, err
	}
	set.SourceSum, _ = fileSum(set.Source)
	if err := firmware.SaveBuildSettings(row.Path, set); err != nil {
		return nil, err
	}
	watcherOf(s).took[row.Path] = set.SourceSum
	fillLibrary(s, w)
	restarted := []string{}
	for _, n := range s.Nodes() {
		if n.Firmware.Version != row.Version || n.Firmware.Board != row.Board || s.Engine() == nil {
			continue
		}
		if en, ok := s.Engine().NodeByName(n.Name); !ok || en.Firmware == nil {
			continue
		}
		b := session.Build{Version: row.Version, Board: row.Board}
		if err := s.Reflash(context.Background(), st, n.Name, b, w.Seed); err != nil {
			return nil, err
		}
		restarted = append(restarted, n.Name)
	}
	w.Say(fmt.Sprintf("took %s again from %s; restarting %d running nodes on it", row.Version, filepath.Base(set.Source), len(restarted)))
	return map[string]any{"version": row.Version, "board": row.Board, "source": set.Source, "restarted": restarted}, nil
}

func boardOrHost(b string) string {
	if b == "" {
		return "this computer"
	}
	return b
}

// replaceBuild writes the new build beside the old and renames it over it.
// Swapped in rather than written in place, because a node may be running the
// old file: a program being executed cannot be opened for writing on Linux,
// and an emulator part way through reading an image would read half of each.
func replaceBuild(src, dst string, f emulated.FileFacts, executable bool) error {
	tmp := dst + ".new"
	var err error
	switch {
	case f.Converted():
		err = emulated.WriteBoardUF2(src, tmp)
	case f.Joined:
		err = emulated.WriteJoined(src, tmp)
	default:
		err = copyOut(src, tmp)
	}
	if err == nil && executable {
		err = os.Chmod(tmp, 0o755) //nolint:gosec // a build for this machine has to be executable
	}
	if err == nil {
		err = firmware.SwapIn(tmp, dst)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

func copyOut(src, dst string) error {
	in, err := os.Open(src) //nolint:gosec // the file a build was imported from
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst) //nolint:gosec // beside the build, in the firmware cache
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// fileSum is a file's SHA-256, which is what decides that a build changed: a
// build tool touches its output on a build that changed nothing, and that is
// not a reason to restart a bench.
func fileSum(path string) (string, error) {
	f, err := os.Open(path) //nolint:gosec // the file a build was imported from
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
