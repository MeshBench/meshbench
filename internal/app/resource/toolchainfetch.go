package resource

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware/unpack"
)

// Fetch downloads one tool, verifies it, unpacks it and leaves it under the
// name the emulator lookup asks for.
//
// Streamed to a temporary file rather than held in memory: Renode's package is
// 61 MB packed and several times that unpacked, and holding it would put a
// spike on a machine that is about to run an emulator on it.
func (t *Toolchain) Fetch(ctx context.Context, name, _ string,
	progress func(done, total int64)) error {

	rel, ok := releaseNamed(name)
	if !ok {
		return fmt.Errorf("resource: no emulator tool called %s is known", name)
	}
	a, ok := rel.asset()
	if !ok {
		return fmt.Errorf("resource: %s", rel.unavailableBecause())
	}
	if t.Dir == "" {
		return fmt.Errorf("resource: no tools directory to put %s in", name)
	}
	if err := os.MkdirAll(t.Dir, 0o755); err != nil {
		return err
	}
	if a.Kind == assembled {
		if err := t.assembleLinuxVM(ctx, rel, progress); err != nil {
			return err
		}
		return t.noteRelease(rel)
	}

	tmp, err := t.download(ctx, rel, a, progress)
	if err != nil {
		return err
	}
	// The archive is worth nothing once unpacked, and 61 MB of it is worth
	// less than nothing on the disk this page exists to account for.
	defer func() { _ = os.Remove(tmp) }()

	if err := t.install(rel, a, tmp); err != nil {
		return err
	}
	return t.noteRelease(rel)
}

func releaseNamed(name string) (toolRelease, bool) {
	for _, r := range toolReleases {
		if r.Name == name {
			return r, true
		}
	}
	return toolRelease{}, false
}

// download streams the asset to a temporary file, hashing as it goes, and
// refuses anything whose digest is not the one this was written against.
func (t *Toolchain) download(ctx context.Context, rel toolRelease, a toolAsset,
	progress func(done, total int64)) (string, error) {

	return Verified{
		URL: a.URL, SHA256: a.SHA256, Bytes: a.Bytes,
		Name: rel.Name, Dir: t.Dir, HTTP: t.HTTP,
	}.To(ctx, progress)
}

// install puts a verified download where the lookup will find it, and checks
// that what landed is an executable this machine can run before saying so.
func (t *Toolchain) install(rel toolRelease, a toolAsset, tmp string) error {
	link := t.installedAt(rel)
	if a.Kind == plainFile {
		// 0755 rather than something tighter: this is an executable, and a
		// downloaded emulator that cannot be executed is not an installation.
		if err := os.Chmod(tmp, 0o755); err != nil { //nolint:gosec // a tool has to be runnable
			return err
		}
		if err := os.Rename(tmp, link); err != nil {
			return err
		}
		return t.verify(link, rel, a)
	}
	if err := t.unpack(rel, a, tmp); err != nil {
		return err
	}
	inner := filepath.Join(t.Dir, filepath.FromSlash(a.Binary))
	// A link rather than a copy, because both emulators resolve their own path
	// to find what sits beside them: QEMU's ROM images are in share/ next to
	// its bin/, and Renode's runtime walks its own directory. A bare copy of
	// the binary into the tools directory starts and then cannot find any of
	// it.
	//
	// Not fatal when it cannot be made. Windows grants symbolic links only to
	// an elevated process or a machine in developer mode, and refusing the
	// whole install over one would mean no Windows machine could ever fetch an
	// emulator. The lookup searches this directory's subdirectories too, so the
	// link is a convenience rather than the mechanism.
	if err := os.Remove(link); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Symlink(filepath.FromSlash(a.Binary), link); err != nil {
		if runtime.GOOS != "windows" {
			return err
		}
	}
	return t.verify(inner, rel, a)
}

// unpack puts an archive's tree in place whole or not at all. It is unpacked
// to one side and moved in once complete: a tree that stopped half way, by a
// failure or by the window closing, holds the emulator's program without the
// files it needs, and a lookup would take that for an installation.
func (t *Toolchain) unpack(rel toolRelease, a toolAsset, archive string) error {
	side, err := os.MkdirTemp(t.Dir, ".unpacking-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(side) }()
	if err := unpack.Archive(archive, filepath.Join(side, a.Into), a.Kind, a.Skip); err != nil {
		return err
	}
	if !fileExists(filepath.Join(side, filepath.FromSlash(a.Binary))) {
		return fmt.Errorf("resource: %s unpacked without %s in it", rel.Name, a.Binary)
	}
	root := filepath.Join(t.Dir, a.Root)
	if err := os.RemoveAll(root); err != nil {
		return err
	}
	// Windows refuses to move a folder while a virus scanner is still reading
	// what was just written in it, so it is asked again for a while.
	for wait := 100 * time.Millisecond; ; wait *= 2 {
		err := os.Rename(filepath.Join(side, a.Root), root)
		if err == nil || runtime.GOOS != "windows" || wait > 10*time.Second {
			return err
		}
		time.Sleep(wait)
	}
}

// verify is the last check, and it deliberately runs after the file is in
// place: what has to be true is that the thing the lookup will pick up is
// runnable here, not that some file in a temporary directory was.
func (t *Toolchain) verify(path string, rel toolRelease, a toolAsset) error {
	if err := checkExecutable(path, a.Magic); err != nil {
		// Taken back out again. A tool that is present and unrunnable is worse
		// than one that is absent: absent has an error that says what to do.
		_ = os.Remove(t.installedAt(rel))
		if a.Root != "" {
			_ = os.RemoveAll(filepath.Join(t.Dir, a.Root))
		}
		return err
	}
	return nil
}
