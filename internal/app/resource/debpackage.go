package resource

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

// debFiles reads the named files out of a Debian package's data archive,
// following a symbolic link within the package to the file it names, as
// a library's soname usually is.
//
// A .deb is an ar archive; the data member is a tar compressed one of three
// ways, by its name.
func debFiles(deb string, want []string) (map[string][]byte, error) {
	f, err := os.Open(deb) //nolint:gosec // a download this fetch just verified
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	r := bufio.NewReader(f)
	magic := make([]byte, 8)
	if _, err := io.ReadFull(r, magic); err != nil || string(magic) != "!<arch>\n" {
		return nil, fmt.Errorf("resource: %s is not a Debian package", deb)
	}
	for {
		h := make([]byte, 60)
		if _, err := io.ReadFull(r, h); err != nil {
			return nil, fmt.Errorf("resource: %s has no data archive", deb)
		}
		name := strings.TrimRight(strings.TrimSpace(string(h[:16])), "/")
		size, err := strconv.ParseInt(strings.TrimSpace(string(h[48:58])), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("resource: %s: bad member header", deb)
		}
		body := io.LimitReader(r, size)
		if strings.HasPrefix(name, "data.tar") {
			return tarFiles(body, name, want)
		}
		if _, err := io.Copy(io.Discard, body); err != nil {
			return nil, err
		}
		if size%2 == 1 {
			_, _ = r.ReadByte()
		}
	}
}

func tarFiles(body io.Reader, name string, want []string) (map[string][]byte, error) {
	var dr io.Reader
	switch path.Ext(name) {
	case ".zst":
		z, err := zstd.NewReader(body)
		if err != nil {
			return nil, err
		}
		defer z.Close()
		dr = z
	case ".xz":
		x, err := xz.NewReader(body)
		if err != nil {
			return nil, err
		}
		dr = x
	case ".gz":
		g, err := gzip.NewReader(body)
		if err != nil {
			return nil, err
		}
		dr = g
	default:
		return nil, fmt.Errorf("resource: a package data archive compressed as %s", name)
	}
	files, links := map[string][]byte{}, map[string]string{}
	tr := tar.NewReader(dr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		p := path.Clean("/" + h.Name)
		switch h.Typeflag {
		case tar.TypeReg:
			var b bytes.Buffer
			if _, err := io.Copy(&b, io.LimitReader(tr, 256<<20)); err != nil {
				return nil, err
			}
			files[p] = b.Bytes()
		case tar.TypeSymlink:
			t := h.Linkname
			if !path.IsAbs(t) {
				t = path.Join(path.Dir(p), t) //nolint:gosec // a name looked up in memory, never a path written to
			}
			links[p] = t
		}
	}
	out := map[string][]byte{}
	for _, w := range want {
		p := w
		for hops := 0; hops < 8; hops++ {
			if t, ok := links[p]; ok {
				p = t
			}
		}
		b, ok := files[p]
		if !ok {
			return nil, fmt.Errorf("resource: the package has no %s", w)
		}
		out[w] = b
	}
	return out, nil
}
