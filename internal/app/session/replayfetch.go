// A recorded day of traffic, read from CoreScope rather than from a file.
//
// replay.frames flies a day from a CSV, which only somebody running openHop
// has. CoreScope already holds every frame each of its observers heard, so
// one observer's day is the same recording: its copies, at the moments it
// heard them, on the paths it heard them by. It is written to disk in the
// shape replay.frames reads, so the replay itself has one way in.
package session

import (
	"context"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/world/provider"
)

// replayListed and replayFetched are the workers' answers.
type replayListed struct {
	observers []provider.Observer
	err       error
}

type replayFetched struct {
	path   string
	frames int
	err    error
}

func registerReplayFetchVerbs(st *state.Store) {
	st.Handle("replay.observers", func(w *state.World, p any) (any, error) {
		src := w.ReplaySource
		if src.Busy != "" {
			return nil, fmt.Errorf("already fetching the %s; wait for it to finish", src.Busy)
		}
		u := strings.TrimRight(strings.TrimSpace(primaryString(p, "url")), "/")
		if u == "" {
			return nil, badParams("replay.observers: url is the CoreScope deployment to read, like https://corescope.example.net")
		}
		w.ReplaySource = state.ReplaySource{URL: u, Busy: "observers"}
		startReplayJob(w, "replay-observers", "listing the observers at "+u)
		go func() {
			obs, err := (&provider.CoreScope{BaseURL: u}).Observers(context.Background())
			_, _ = st.Do(context.Background(), "replay.listed", replayListed{obs, err})
		}()
		return map[string]any{"url": u, "fetching": true}, nil
	})

	st.HandleInternal("replay.listed", func(w *state.World, p any) (any, error) {
		got, ok := p.(replayListed)
		if !ok {
			return nil, WrongCallback("replay.listed")
		}
		src := &w.ReplaySource
		src.Busy = ""
		if got.err != nil {
			src.Failed = plain.Why(got.err)
			endReplayJob(w, "replay-observers", "listing the observers failed: "+src.Failed)
			return nil, nil //nolint:nilerr // the failure is reported above; the callback itself did its job
		}
		src.Observers = make([]state.ReplayObserver, 0, len(got.observers))
		for _, o := range got.observers {
			seen := ""
			if !o.LastSeen.IsZero() {
				seen = o.LastSeen.Format(time.RFC3339)
			}
			src.Observers = append(src.Observers, state.ReplayObserver{ID: o.ID, Name: o.Name, Packets: o.Packets, LastSeen: seen})
		}
		endReplayJob(w, "replay-observers", "")
		return map[string]any{"observers": len(src.Observers)}, nil
	})

	st.Handle("replay.fetch", func(w *state.World, p any) (any, error) {
		src := &w.ReplaySource
		if src.Busy != "" {
			return nil, fmt.Errorf("already fetching the %s; wait for it to finish", src.Busy)
		}
		if len(src.Observers) == 0 {
			return nil, fmt.Errorf("list a CoreScope deployment's observers first, with replay.observers")
		}
		who, _ := namedField(p, "observer")
		obs, ok := findObserver(src.Observers, who)
		if !ok {
			return nil, badParams("replay.fetch: %s has no observer called %q", src.URL, who)
		}
		d, _ := namedField(p, "day")
		day, err := time.Parse("2006-01-02", d)
		if err != nil {
			return nil, badParams("replay.fetch: day is YYYY-MM-DD, not %q", d)
		}
		today := time.Now().UTC().Truncate(24 * time.Hour)
		if day.After(today) {
			return nil, badParams("replay.fetch: %s has not happened yet", d)
		}
		path, err := replayPath(obs, d)
		if err != nil {
			return nil, err
		}
		src.Observer, src.Day, src.Path, src.Frames, src.Failed, src.Read, src.Of = obs.Name, d, "", 0, "", 0, 0
		// A finished day does not change, so one already on disk is the
		// answer; today's is still being heard and is fetched again.
		if n, ok := framesOnDisk(path); ok && day.Before(today) {
			src.Path, src.Frames = path, n
			return map[string]any{"path": path, "frames": n, "kept": true}, nil
		}
		src.Busy = "day"
		startReplayJob(w, "replay-fetch", fmt.Sprintf("fetching %s from %s", d, obs.Name))
		c := &provider.CoreScope{BaseURL: src.URL}
		go func() {
			frames, err := c.HeardBy(context.Background(), obs.ID, day, day.Add(24*time.Hour), func(done, total int) {
				_, _ = st.Do(context.Background(), "replay.reading", [2]int{done, total})
			})
			n := 0
			if err == nil {
				n, err = len(frames), writeReplayCSV(path, frames)
			}
			_, _ = st.Do(context.Background(), "replay.fetched", replayFetched{path, n, err})
		}()
		return map[string]any{"path": path, "fetching": true}, nil
	})

	st.HandleInternal("replay.reading", func(w *state.World, p any) (any, error) {
		n, ok := p.([2]int)
		if !ok {
			return nil, WrongCallback("replay.reading")
		}
		if w.ReplaySource.Busy == "day" {
			w.ReplaySource.Read, w.ReplaySource.Of = n[0], n[1]
		}
		return nil, nil
	})

	st.HandleInternal("replay.fetched", func(w *state.World, p any) (any, error) {
		got, ok := p.(replayFetched)
		if !ok {
			return nil, WrongCallback("replay.fetched")
		}
		src := &w.ReplaySource
		src.Busy = ""
		if got.err != nil {
			src.Failed = plain.Why(got.err)
			endReplayJob(w, "replay-fetch", "fetching the day failed: "+src.Failed)
			return nil, nil //nolint:nilerr // the failure is reported above; the callback itself did its job
		}
		src.Path, src.Frames = got.path, got.frames
		endReplayJob(w, "replay-fetch", "")
		w.Say(fmt.Sprintf("%d frames heard by %s on %s", got.frames, src.Observer, src.Day))
		return map[string]any{"frames": got.frames}, nil
	})

	st.Handle("replay.source", func(w *state.World, _ any) (any, error) {
		src := w.ReplaySource
		obs := make([]map[string]any, 0, len(src.Observers))
		for _, o := range src.Observers {
			obs = append(obs, map[string]any{"id": o.ID, "name": o.Name, "packets": o.Packets, "last_seen": o.LastSeen})
		}
		return map[string]any{"url": src.URL, "observers": obs, "busy": src.Busy, "failed": src.Failed,
			"observer": src.Observer, "day": src.Day, "path": src.Path, "frames": src.Frames,
			"read": src.Read, "of": src.Of}, nil
	})
}

func startReplayJob(w *state.World, id, what string) {
	w.Jobs = append(finishJob(w.Jobs, id), state.Job{ID: id, What: what, Total: 1})
}

// endReplayJob finishes the job, failed when there is a reason.
func endReplayJob(w *state.World, id, failed string) {
	w.Jobs = finishJob(w.Jobs, id)
	if failed == "" {
		return
	}
	for i := range w.Jobs {
		if w.Jobs[i].ID == id {
			w.Jobs[i].Failed, w.Jobs[i].What = true, failed
		}
	}
	w.Say(failed)
}

// findObserver matches a name or an id, ignoring case.
func findObserver(list []state.ReplayObserver, who string) (state.ReplayObserver, bool) {
	for _, o := range list {
		if strings.EqualFold(o.Name, who) || strings.EqualFold(o.ID, who) {
			return o, true
		}
	}
	return state.ReplayObserver{}, false
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// replayPath is where an observer's day is kept: by id, since two observers
// may share a name, and by name too, so the file says whose it is.
func replayPath(o state.ReplayObserver, day string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("nowhere to keep the day: %w", err)
	}
	id := o.ID
	if len(id) > 12 {
		id = id[:12]
	}
	name := strings.Trim(unsafeName.ReplaceAllString(o.Name, "-"), "-")
	return filepath.Join(cache, "meshbench", "replay", fmt.Sprintf("%s-%s-%s.csv", name, id, day)), nil
}

// framesOnDisk counts the frames in a day already kept.
func framesOnDisk(path string) (int, bool) {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return 0, false
	}
	return strings.Count(string(b), "\n") - 1, true
}

// writeReplayCSV keeps the day in openHop's export shape, whole or not at all.
func writeReplayCSV(path string, frames []provider.HeardFrame) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	cw := csv.NewWriter(f)
	_ = cw.Write([]string{"timestamp", "raw_packet"})
	for _, fr := range frames {
		_ = cw.Write([]string{strconv.FormatFloat(float64(fr.At.UnixMilli())/1000, 'f', 3, 64), hex.EncodeToString(fr.Raw)})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}
