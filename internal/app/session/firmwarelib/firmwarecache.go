// What goes into the firmware cache, and what comes out of it.
//
// Beside the library that lists builds rather than inside it: listing is a
// question and these three are changes to the disk, with a refusal each that
// only matters here - a download that lands nowhere the library reads, an
// import of half an image, a delete handed a path outside the cache.
package firmwarelib

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

func registerFirmwareCache(st *state.Store, s *session.Sim) {
	st.Handle("firmware.download", func(w *state.World, p any) (any, error) {
		role, _ := session.StringField(p, "role")
		role = firmware.CanonicalRole(role)
		version, _ := session.NamedField(p, "version")
		board, _ := session.NamedField(p, "board")
		if role == "" || version == "" {
			return nil, fmt.Errorf("firmware.download needs a role and a version")
		}
		// The board is part of the id, because it is part of what is being
		// downloaded. Without it every board image for one role and version
		// shared a row, so downloading three boards in turn left three rows
		// under one id: the second download's progress overwrote the first's
		// "finished", the finished row came back to life as unfinished, and
		// job.list never went idle again for the rest of the session. A host
		// build has no board, and its id is unchanged.
		id, what := downloadJob(role, version, board)
		w.StartJob(state.Job{ID: id, What: what, Total: 1})
		go func() {
			ctx := context.Background()
			// Bytes rather than one step: the job used to sit at 0 of 1 until
			// the file landed, which on a slow link is what a stall looks
			// like. Reported per whole percent by the catalogue.
			err := downloadBuildProgress(ctx, role, version, board,
				func(got, total int64) {
					_, _ = st.Do(ctx, "job.progress", state.Job{
						ID: id, What: what,
						Done: int(got / 1024), Total: int(total / 1024),
					})
				})
			done := "downloaded " + role + " " + version
			if board != "" {
				done += " for " + board
			}
			if err != nil {
				done = "download failed: " + plain.Why(err)
				diag.Printf("firmware", "download %s %s %s: %v", role, version, board, err)
			}
			_, _ = st.Do(ctx, "job.progress", state.Job{
				ID: id, What: done, Done: 1, Total: 1,
				Finished: true, Failed: err != nil})
			// Both lists: what is installed, and the library the panel draws.
			// Only the first was refreshed, so a finished download left the
			// row saying "not downloaded" until something else happened to
			// rebuild it - which is why downloading looked like it did
			// nothing at all.
			_, _ = st.Do(ctx, "firmware.installed", nil)
			_, _ = st.Do(ctx, "firmware.library", nil)
		}()
		return map[string]any{"downloading": true, "role": role,
			"version": version, "board": board, "job": id}, nil
	})

	st.Handle("firmware.import", func(w *state.World, p any) (any, error) {
		path, _ := session.StringField(p, "path")
		role, _ := session.NamedField(p, "role")
		role = firmware.CanonicalRole(role)
		board, _ := session.NamedField(p, "board")
		if path == "" || role == "" {
			return nil, session.BadParams("firmware.import needs a path and a role")
		}
		// The label is what the library will know it by, and what a node pins.
		// Left out it is a timestamp rather than the constant it used to be:
		// every import called itself "imported", so a second one replaced the
		// first in place and nothing could say which of two local builds was
		// running.
		label, _ := session.NamedField(p, "label")
		if label == "" {
			// A command-line path called it "version"
			// and the handler read neither, so every import through them was
			// stamped with a timestamp - and cmd_dev then pinned nodes to a
			// version that had never been created. Accepted here as well as
			// fixed there, because scripts written against the old name are
			// already out in the world.
			label, _ = session.NamedField(p, "version")
		}
		chosen := path
		path, done, err := wholeFlash(path, board)
		if err != nil {
			return nil, err
		}
		defer done()
		if err := session.RefuseHalfAnImage(path, board); err != nil {
			return nil, err
		}
		cat := &firmware.Catalogue{CacheDir: firmware.DefaultCacheDir()}
		img, err := cat.Import(path, board, role, firmware.ImportLabel(label))
		if err != nil {
			return nil, err
		}
		// What the build speaks travels with it, so a third-party firmware is
		// not sent MeshCore's provisioning the first time it is run. Where it
		// came from too, so it can be taken again when that file changes.
		set := firmware.LoadBuildSettings(img.URL)
		if d, ok := session.NamedField(p, "dialect"); ok && normalDialect(d) != "" {
			set.Dialect = normalDialect(d)
		}
		set.Source, _ = session.NamedField(p, "source")
		if set.Source == "" {
			set.Source = chosen
		}
		if abs, err := filepath.Abs(set.Source); err == nil {
			set.Source = abs
		}
		set.SourceSum, _ = set.Sum()
		if board == "" && set.Linux == nil {
			set.Linux = onlyInVM(path)
		}
		if err := firmware.SaveBuildSettings(img.URL, set); err != nil {
			return nil, err
		}
		watcherOf(s).took[takenFrom(img.URL, set)] = set.SourceSum
		fillLibrary(s, w)
		w.Say("imported " + img.Version + " as " + role)
		return map[string]any{
			"version": img.Version, "role": role,
			"board": img.Board, "path": img.URL, "bytes": img.Size,
		}, nil
	})

	st.Handle("firmware.delete", func(w *state.World, p any) (any, error) {
		path, _ := session.StringField(p, "path")
		if path == "" {
			return nil, fmt.Errorf("firmware.delete needs a path")
		}
		cache := firmware.DefaultCacheDir()
		clean := filepath.Clean(path)
		// Refuse anything outside the cache. A verb that deletes a path it was
		// handed is a verb that deletes whatever a mistake hands it.
		if rel, err := filepath.Rel(cache, clean); err != nil ||
			rel == ".." || len(rel) > 2 && rel[:3] == "../" {
			return nil, fmt.Errorf("%s is not inside the firmware cache", path)
		}
		// A build is a file with its digest and settings beside it, and the
		// one Remove takes all three; a copy of it here left the digest
		// behind, and a later import of the same name inherited it.
		if fi, err := os.Stat(clean); err == nil && fi.IsDir() {
			if err := os.RemoveAll(clean); err != nil {
				return nil, err
			}
		} else if err := firmware.Remove(cache, firmware.Installed{Path: clean}); err != nil {
			return nil, err
		}
		// The library the panels draw, not only the directory: a delete that
		// left the row behind read as a delete that did nothing, and the
		// only caller that refreshed was the one panel that remembered to.
		fillLibrary(s, w)
		w.Say("deleted " + filepath.Base(clean))
		return map[string]any{"deleted": clean}, nil
	})
}

func downloadBuildProgress(ctx context.Context, role, version, board string,
	onProgress func(done, total int64),
) error {
	cache := firmware.DefaultCacheDir()
	if board != "" {
		bc := &emulated.BoardCatalogue{CacheDir: cache, OnProgress: onProgress}
		// Every release rather than the one whose tag is this version,
		// because there is no such tag. The catalogue derives a build's
		// version from its asset name - v1.17.1 - while MeshCore tags its
		// releases by role, repeater-v1.17.1, so asking for
		// releases/tags/v1.17.1 answered 404 for every board image ever
		// offered and no emulated board could be fetched at all. ListAll
		// is what filled the library, so this finds the row the same way
		// it was listed.
		imgs, err := bc.ListAll(ctx)
		if err != nil {
			return err
		}
		// Through Runnable first, which is the rule for "an emulator could
		// actually boot this" and lives one file away.
		//
		// Upstream publishes both variants for every ESP32 board, named apart
		// only by "-merged", and the catalogue's regex makes that an optional
		// group - so both parse to the same board, role and version, and this
		// took whichever the listing happened to yield first. For most boards
		// that was the bare application: no bootloader, no partition table,
		// and the ROM reads the application header as a bootloader and panics
		// with a Guru Meditation the workbench never sees. Generic_E22_sx1262
		// happened to yield the merged one, which is why every earlier pass of
		// the emulated-board scenario used that board and worked.
		runnable := emulated.Runnable(imgs, nil)
		for _, img := range runnable {
			// Matched on the role the library offered, which carries the
			// transport for a companion: two images share the plain role and
			// only one of them is the one that was asked for.
			if img.RoleName() == role && img.Board == board && img.Version == version {
				_, err := bc.Ensure(ctx, img)
				return err
			}
		}
		// Nothing bootable, but something matching: say which, because "no
		// build" is wrong and sends somebody looking for a release that is
		// right there.
		for _, img := range imgs {
			if img.RoleName() == role && img.Board == board && img.Version == version {
				return fmt.Errorf("the only %s %s published for %s is %s, which %s",
					role, version, board, img.Name, notBootableBecause(img))
			}
		}
		return fmt.Errorf("no %s build of %s for %s", role, version, board)
	}
	nc := &firmware.NativeCatalogue{CacheDir: cache}
	_, err := nc.Ensure(ctx, role, version)
	return err
}

// downloadJob is one download's row: its id and what it says it is doing.
//
// The board is part of both, because it is part of what is being downloaded.
// Without it every board image for one role and version shared a row, so
// downloading three boards in turn left three rows under one id: the second
// download's progress overwrote the first's "finished", the finished row came
// back to life as unfinished, and job.list never went idle again for the rest
// of the session. A host build has no board and keeps the id it had.
func downloadJob(role, version, board string) (id, what string) {
	id = "fw-" + version + "-" + role
	what = "downloading " + role + " " + version
	if board != "" {
		id += "-" + board
		what += " for " + board
	}
	return id, what
}

// notBootableBecause is why Runnable left an image out, in the image's own
// terms.
func notBootableBecause(img emulated.BoardImage) string {
	switch {
	case img.Format == "bin" && !img.Merged:
		return "is the application on its own rather than a whole flash image: " +
			"it starts at 0x10000 and a board starts from the bootloader. " +
			"Nothing here can boot it"
	case img.Format != "bin" && img.Format != "uf2":
		return "is a " + img.Format + " file, which neither emulator loads"
	}
	return "no emulator here can boot"
}
