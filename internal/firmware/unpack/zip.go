package unpack

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
)

// extractZip unpacks a zip, which is how Renode publishes its Windows build.
//
// A separate reader because a zip has a central directory rather than a stream
// of headers, so nothing in the tar path can be reused. What is shared is the
// rules that matter: every entry lands inside the tree, a link is followed only
// to somewhere inside it, and nothing is written that is larger than anything
// published here is.
func extractZip(src, dir string, skip func(string) bool) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("%s will not open as a zip: %w", src, err)
	}
	defer func() { _ = r.Close() }()
	// Links last, because on Windows one is a copy of what it points at, and
	// that has to be there to copy.
	var links []*zip.File
	for _, e := range r.File {
		if skip(e.Name) {
			continue
		}
		if e.Mode()&os.ModeSymlink != 0 {
			links = append(links, e)
			continue
		}
		if err := writeZipEntry(e, dir); err != nil {
			return err
		}
	}
	for _, e := range links {
		if err := writeZipLink(e, dir); err != nil {
			return err
		}
	}
	return nil
}

func writeZipEntry(e *zip.File, dir string) error {
	dst, err := Join(dir, e.Name)
	if err != nil {
		return err
	}
	if e.FileInfo().IsDir() {
		return os.MkdirAll(dst, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	rc, err := e.Open()
	if err != nil {
		return err
	}
	defer func() { _ = rc.Close() }()
	// The zip's own mode, masked, for the same reason the tar path masks: the
	// executable bit matters and setuid is not something an emulator download
	// gets to set. A zip written on Windows carries no mode at all, which
	// arrives as 0666 and would leave a Renode nobody can run, so anything
	// without the bit gets it.
	perm := e.Mode().Perm()
	if perm&0o111 == 0 {
		perm = 0o755
	}
	return writeFile(rc, dst, perm, int64(e.UncompressedSize64))
}

// writeZipLink makes the link an entry holds: its text is the file's content.
func writeZipLink(e *zip.File, dir string) error {
	dst, err := Join(dir, e.Name)
	if err != nil {
		return err
	}
	rc, err := e.Open()
	if err != nil {
		return err
	}
	defer func() { _ = rc.Close() }()
	text, err := io.ReadAll(io.LimitReader(rc, 4096))
	if err != nil {
		return err
	}
	return writeLink(e.Name, string(text), dir, dst)
}

// writeLink makes a symbolic link, having first established that following it
// lands inside the tree being unpacked.
//
// The link text is not what has to be checked: Renode's package carries
// "../../IntegrationLibrary/libs/socket-cpp", which leaves its own directory
// and is perfectly legitimate. What matters is where that arrives, so the
// target is resolved against the entry's own place in the archive - in archive
// coordinates, with path rather than filepath - and then checked like any
// other entry.
func writeLink(name, text, dir, dst string) error {
	if path.IsAbs(text) || filepath.IsAbs(text) {
		return fmt.Errorf("%s links to an absolute path", name)
	}
	target, err := Join(dir, path.Join(path.Dir(name), text))
	if err != nil {
		return fmt.Errorf("%s links outside its own folder", name)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	// Replaced rather than added to, so a re-fetch over an existing tree
	// leaves the same thing a first fetch would.
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	if runtime.GOOS == "windows" {
		return copyTarget(target, dst)
	}
	return os.Symlink(text, dst)
}

// copyTarget puts a copy where a link would be. Windows grants symbolic links
// only to an elevated process or a machine in developer mode, and an ordinary
// one has to be able to install every emulator.
func copyTarget(target, dst string) error {
	st, err := os.Stat(target)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return os.CopyFS(dst, os.DirFS(target))
	}
	f, err := os.Open(target) //nolint:gosec // inside the tree, checked by Join
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return writeFile(f, dst, st.Mode().Perm(), st.Size())
}
