// Package unpack opens the archives things are published in: a tar packed with
// gzip or xz, or a zip.
package unpack

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ulikunitz/xz"
)

// Kind is how an archive is packed.
type Kind string

const (
	TarGzip Kind = "tar.gz"
	TarXZ   Kind = "tar.xz"
	Zip     Kind = "zip"
)

// In process rather than by shelling out to tar, which would put the one path
// where "it did not work" is hardest to diagnose at the mercy of whatever tar
// the machine happens to have.

// maxArchiveEntry is the largest single file any of this is allowed to write.
// The emulators are large but their biggest file is under 100 MB, and a
// decompressor with no ceiling is how a hostile archive fills a disk.
const maxArchiveEntry = 512 << 20

// Archive unpacks an archive into dir, keeping the layout the archive
// carries because the tools depend on it: QEMU resolves its own path to find
// its ROM images beside it, and Renode's portable package is a tree its
// runtime walks.
//
// skip names what to leave in the archive, and nil takes all of it.
func Archive(src, dir string, k Kind, skip func(name string) bool) error {
	if skip == nil {
		skip = func(string) bool { return false }
	}
	if k == Zip {
		return extractZip(src, dir, skip)
	}
	f, err := os.Open(src) //nolint:gosec // the archive this fetch just wrote
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	switch k {
	case TarGzip:
		zr, err := gzip.NewReader(f)
		if err != nil {
			return fmt.Errorf("%s will not open as gzip: %w", src, err)
		}
		defer func() { _ = zr.Close() }()
		return writeTar(tar.NewReader(zr), dir, skip)
	case TarXZ:
		// xz rather than gzip because that is what the QEMU fork's
		// cross-compiled matrix publishes, and the standard library has no
		// decompressor for it. Shelling out to tar was the alternative, and it
		// is not one: this has to work on a Windows machine that has no tar,
		// from a desktop application that inherits no PATH.
		zr, err := xz.NewReader(f)
		if err != nil {
			return fmt.Errorf("%s will not open as xz: %w", src, err)
		}
		return writeTar(tar.NewReader(zr), dir, skip)
	default:
		return fmt.Errorf("%s is not an archive this knows how to open", src)
	}
}

func writeTar(tr *tar.Reader, dir string, skip func(string) bool) error {
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading the archive: %w", err)
		}
		if skip(h.Name) {
			continue
		}
		dst, err := Join(dir, h.Name)
		if err != nil {
			return err
		}
		if err := writeEntry(tr, h, dir, dst); err != nil {
			return err
		}
	}
}

// writeEntry puts one archive entry on disk. Anything that is not a directory,
// a regular file or a symbolic link is refused rather than skipped: a device
// node or a hard link in one of these archives means the archive is not what
// this was written against, and quietly ignoring it would produce a tree that
// is subtly not the published one.
func writeEntry(tr *tar.Reader, h *tar.Header, dir, dst string) error {
	switch h.Typeflag {
	case tar.TypeDir:
		return os.MkdirAll(dst, 0o755)
	case tar.TypeSymlink:
		return writeLink(h.Name, h.Linkname, dir, dst)
	case tar.TypeXGlobalHeader:
		// Metadata for the entries after it, not a file: GitHub's branch
		// archives open with one carrying the commit.
		return nil
	case tar.TypeReg:
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		// The archive's own mode, masked: the executable bit is load-bearing
		// here, and setuid is not something an emulator download gets to set.
		return writeFile(tr, dst, os.FileMode(h.Mode).Perm(), h.Size)
	default:
		return fmt.Errorf("the archive holds %s, which is not a file, "+
			"a directory or a link", h.Name)
	}
}

func writeFile(r io.Reader, dst string, mode os.FileMode, size int64) error {
	if size > maxArchiveEntry {
		return fmt.Errorf("%s claims to be %d bytes, which is more than "+
			"anything published here is", dst, size)
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode) //nolint:gosec // dst is inside the tools directory, checked by Join
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, io.LimitReader(r, maxArchiveEntry)); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// Join resolves an archive entry's name inside dir, refusing anything that
// would land outside it.
//
// An archive is somebody else's data even when it is our own fork's release,
// and "../../.ssh/authorized_keys" is a path a tar file is perfectly able to
// carry. The check is on the cleaned result rather than on the name, because
// "a/../../b" contains no leading "..".
func Join(dir, name string) (string, error) {
	clean := filepath.Clean(filepath.Join(dir, filepath.FromSlash(name)))
	if clean != filepath.Clean(dir) &&
		!strings.HasPrefix(clean, filepath.Clean(dir)+string(os.PathSeparator)) {
		return "", fmt.Errorf("the archive holds %s, which would land "+
			"outside its own folder", name)
	}
	return clean, nil
}
