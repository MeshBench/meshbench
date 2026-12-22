package resource

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
)

// The kernel unpacks newc records: magic, thirteen hex fields, the name
// NUL-terminated and padded to four, the data padded to four.
func TestCPIOIsNewc(t *testing.T) {
	var b bytes.Buffer
	if err := linuxvm.WriteCPIO(&b, map[string]linuxvm.CPIOEntry{
		"/init": {Data: []byte("abc"), Mode: 0o755},
		"/opt":  {Dir: true, Mode: 0o755},
	}); err != nil {
		t.Fatal(err)
	}
	var names []string
	for r := b.Bytes(); len(r) >= 110; {
		if string(r[:6]) != "070701" {
			t.Fatalf("a record starting %q", r[:6])
		}
		size, _ := strconv.ParseUint(string(r[54:62]), 16, 32)
		nlen, _ := strconv.ParseUint(string(r[94:102]), 16, 32)
		name := string(r[110 : 110+nlen-1])
		names = append(names, name)
		off := 110 + int(nlen)
		off += (4 - off%4) % 4
		off += int(size)
		off += (4 - off%4) % 4
		r = r[off:]
	}
	if got := strings.Join(names, ","); got != "init,opt,TRAILER!!!" {
		t.Fatalf("records %s", got)
	}
}

// A library is usually its soname as a link to the versioned file; asking
// for the soname has to return the file's bytes.
func TestDebFollowsLinks(t *testing.T) {
	var data bytes.Buffer
	gz := gzip.NewWriter(&data)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "./usr/lib/libx.so.6.0.1", Mode: 0o644, Size: 4, Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("real"))
	_ = tw.WriteHeader(&tar.Header{Name: "./usr/lib/libx.so.6", Linkname: "libx.so.6.0.1", Typeflag: tar.TypeSymlink})
	_ = tw.Close()
	_ = gz.Close()
	var deb bytes.Buffer
	deb.WriteString("!<arch>\n")
	member := func(name string, body []byte) {
		fmt.Fprintf(&deb, "%-16s%-12s%-6s%-6s%-8s%-10d`\n", name, "0", "0", "0", "100644", len(body))
		deb.Write(body)
		if len(body)%2 == 1 {
			deb.WriteByte('\n')
		}
	}
	member("debian-binary", []byte("2.0\n"))
	member("control.tar.gz", []byte("x"))
	member("data.tar.gz", data.Bytes())
	p := filepath.Join(t.TempDir(), "x.deb")
	if err := os.WriteFile(p, deb.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := debFiles(p, []string{"/usr/lib/libx.so.6"})
	if err != nil {
		t.Fatal(err)
	}
	if string(got["/usr/lib/libx.so.6"]) != "real" {
		t.Fatalf("got %q", got["/usr/lib/libx.so.6"])
	}
}
