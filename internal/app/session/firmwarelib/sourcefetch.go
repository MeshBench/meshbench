package firmwarelib

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/firmware/sources"
)

// sourceRead is a check's answer, handed back to the store.
type sourceRead struct {
	id  string
	err error
}

// sourceFetched is a fetch's answer.
type sourceFetched struct {
	b    sources.Build
	path string
	// boot is the bootloader the build is installed behind, below the
	// bootloader folder, or "".
	boot string
}

func registerSourceFetch(st *state.Store, s *session.Sim) {
	// Network, and only when asked: a source is read from its publisher when this
	// is called, and otherwise from what the last read left on disk.
	st.Handle("firmware.sources.check", func(w *state.World, p any) (any, error) {
		only, _ := session.StringField(p, "source")
		all, err := sourceStore().List()
		if err != nil {
			return nil, err
		}
		var todo []sources.Source
		for _, src := range all {
			if src.Kind != sources.KindFolder && (only == "" || src.ID == only) {
				todo = append(todo, src)
			}
		}
		if len(todo) == 0 {
			return nil, fmt.Errorf("no source to check called %s", only)
		}
		ids := checkSources(st, s, w, todo)
		return map[string]any{"checking": ids}, nil
	})

	st.HandleInternal("firmware.sources.read", func(w *state.World, p any) (any, error) {
		r, ok := p.(sourceRead)
		if !ok {
			return nil, session.WrongCallback("firmware.sources.read")
		}
		ss := sourcesOf(s)
		delete(ss.reading, r.id)
		if errors.Is(r.err, sources.ErrNoRepository) && neverRead(r.id) {
			// Just typed, and there is no such place. Kept, it sat in the list
			// failing for ever.
			_ = sourceStore().Remove(r.id)
			w.Warn(plain.Why(r.err) + ", so it was not kept as a source")
			return nil, nil
		}
		if r.err != nil {
			ss.failed[r.id] = plain.Why(r.err)
			w.Say("could not read the firmware source " + r.id + ": " + plain.Why(r.err))
			return nil, nil //nolint:nilerr // the failure is reported above; the callback itself did its job
		}
		delete(ss.failed, r.id)
		return nil, nil
	})

	// Fetching a build puts it in the library under its label, for a node
	// to pin; one that only real hardware can run is refused with why.
	st.Handle("firmware.source.fetch", func(w *state.World, p any) (any, error) {
		id, _ := session.StringField(p, "source")
		file, _ := session.StringField(p, "file")
		version, _ := session.StringField(p, "version")
		if id == "" || file == "" {
			return nil, session.BadParams("firmware.source.fetch needs a source and a file")
		}
		bs, err := filteredBuilds("", "", id, true)
		if err != nil {
			return nil, err
		}
		var b *sources.Build
		for i := range bs {
			// Newest first, so without a version the newest is taken: a build
			// for this computer has one file name in every release.
			if bs[i].File == file && (version == "" || bs[i].Version == version) {
				b = &bs[i]
				break
			}
		}
		switch {
		case b == nil:
			return nil, fmt.Errorf("%s has no build called %s; check the source again if it is new", id, file)
		case b.Runs == sources.RunsFlashOnly:
			return nil, fmt.Errorf("%s runs only on real hardware: %s", file, b.Why)
		}
		job := "source " + id + " " + file
		w.StartJob(state.Job{ID: job, What: "fetching " + file, Total: 1})
		go func(b sources.Build) {
			path, err := fetchFile(context.Background(), b, func(got, total int64) {
				_, _ = st.Do(context.Background(), "job.progress", state.Job{ID: job, What: "fetching " + b.File, Done: int(got / 1024), Total: int(total / 1024)})
			})
			var boot string
			if err == nil {
				boot, err = fetchBootloader(context.Background(), b)
			}
			// Into the library before the job ends, so whoever waited on the
			// job finds the build there.
			if err == nil {
				_, err = st.Do(context.Background(), "firmware.source.fetched", sourceFetched{b: b, path: path, boot: boot})
			}
			done := "fetched " + b.File + " as " + b.Label()
			if err != nil {
				done = "could not fetch " + b.File + ": " + err.Error()
			}
			_, _ = st.Do(context.Background(), "job.progress", state.Job{ID: job, What: done, Done: 1, Total: 1, Finished: true, Failed: err != nil})
		}(*b)
		return map[string]any{"fetching": file, "label": b.Label(), "role": b.LibraryRole(), "device": b.Device, "job": job}, nil
	})

	st.HandleInternal("firmware.source.fetched", func(w *state.World, p any) (any, error) {
		f, ok := p.(sourceFetched)
		if !ok {
			return nil, session.WrongCallback("firmware.source.fetched")
		}
		board := f.b.Device
		if f.b.Runs == sources.RunsHere {
			board = ""
		}
		path, unpacked, err := unpackedUpdate(f.path)
		if err != nil {
			return nil, err
		}
		defer unpacked()
		path, done, err := wholeFlash(path, board)
		if err != nil {
			return nil, err
		}
		defer done()
		if board != "" && strings.EqualFold(filepath.Ext(path), ".bin") && !emulated.InspectImage(path).Bootable {
			return nil, fmt.Errorf("%s is not a whole flash image, so a board cannot start from it: it may be the application alone", f.b.File)
		}
		cat := &firmware.Catalogue{CacheDir: firmware.DefaultCacheDir()}
		img, err := cat.Import(path, board, f.b.LibraryRole(), f.b.Label())
		if err != nil {
			return nil, fmt.Errorf("it could not go in the library: %s", plain.Why(err))
		}
		if f.boot != "" || f.b.Needs != (sources.Need{}) {
			if err := putNeeds(w, f.b, f.boot, img.URL); err != nil {
				return nil, err
			}
		}
		fillLibrary(s, w)
		w.Say(fmt.Sprintf("%s is in the library as %s %s", f.b.File, f.b.LibraryRole(), f.b.Label()))
		return nil, nil
	})
}

// checkSources reads each source from its publisher, off the store, and keeps what
// came back on disk.
func checkSources(st *state.Store, s *session.Sim, w *state.World, todo []sources.Source) []string {
	ss := sourcesOf(s)
	var ids []string
	for _, src := range todo {
		if ss.reading[src.ID] {
			continue
		}
		ss.reading[src.ID] = true
		ids = append(ids, src.ID)
		go func(src sources.Source) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			rs, err := src.Fetch(ctx, nil)
			if err == nil {
				err = saveRead(src.ID, rs)
			}
			_, _ = st.Do(context.Background(), "firmware.sources.read", sourceRead{id: src.ID, err: err})
		}(src)
	}
	if len(ids) > 0 {
		w.Say(fmt.Sprintf("checking %d firmware source(s) for new builds", len(ids)))
	}
	return ids
}

// neverRead is whether a source has yet to answer once.
func neverRead(id string) bool {
	_, err := os.Stat(cachePath(id))
	return os.IsNotExist(err)
}

func saveRead(id string, rs []sources.Release) error {
	p := cachePath(id)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(readCache{ReadAt: time.Now(), Releases: rs})
	return os.WriteFile(p, b, 0o644)
}

// fetchBootloader is the bootloader a build is installed behind, downloaded
// and laid out as a .hex beside the makers' own. The answer is where it is
// below that folder, or "" for a build that needs none.
func fetchBootloader(ctx context.Context, b sources.Build) (string, error) {
	if b.Bootloader == nil {
		return "", nil
	}
	pkg, err := fetchFile(ctx, sources.Build{Source: b.Source, File: b.Bootloader.Name, URL: b.Bootloader.URL,
		SHA256: strings.TrimPrefix(b.Bootloader.Digest, "sha256:")}, nil)
	if err != nil {
		return "", fmt.Errorf("its bootloader: %w", err)
	}
	hex, err := emulated.WriteBuildBootloader(pkg, filepath.Join(firmware.BootloaderDir(), b.Source))
	if err != nil {
		return "", err
	}
	return b.Source + "/" + filepath.Base(hex), nil
}

// fetchFile is a build's file on this computer: a folder build where it is,
// a published one downloaded and checked against its digest.
func fetchFile(ctx context.Context, b sources.Build, progress func(got, total int64)) (string, error) {
	if b.Path != "" {
		return b.Path, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if err := plain.Refused(resp); err != nil {
		return "", err
	}
	body, err := io.ReadAll(&progressReader{r: io.LimitReader(resp.Body, 64<<20), total: resp.ContentLength, f: progress})
	if err != nil {
		return "", err
	}
	if err := firmware.Verify(body, b.SHA256); err != nil {
		return "", err
	}
	dir := filepath.Join(firmware.DefaultCacheDir(), "sources", "files", b.Source)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, b.File)
	return p, os.WriteFile(p, body, 0o644)
}

type progressReader struct {
	r        io.Reader
	got      int64
	total    int64
	f        func(got, total int64)
	lastTell int64
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.got += int64(n)
	// Every quarter megabyte, so a job's bar moves without a verb per read.
	if p.f != nil && p.got-p.lastTell >= 256<<10 {
		p.lastTell = p.got
		p.f(p.got, p.total)
	}
	return n, err
}
