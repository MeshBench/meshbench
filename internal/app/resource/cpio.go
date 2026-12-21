package resource

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// cpioEntry is one file or directory in an initramfs.
type cpioEntry struct {
	data []byte
	mode uint32 // permission bits; a nil data with dir set is a directory
	dir  bool
	link string
}

// writeCPIO writes files as the "newc" archive the kernel unpacks an
// initramfs from, parents before children.
func writeCPIO(w io.Writer, files map[string]cpioEntry) error {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	ino := 1
	for _, n := range names {
		e := files[n]
		mode := e.mode
		switch {
		case e.dir:
			mode |= 0o040000
		case e.link != "":
			mode |= 0o120000
			e.data = []byte(e.link)
		default:
			mode |= 0o100000
		}
		if err := cpioRecord(w, ino, strings.TrimPrefix(n, "/"), mode, e.data); err != nil {
			return err
		}
		ino++
	}
	return cpioRecord(w, 0, "TRAILER!!!", 0, nil)
}

func cpioRecord(w io.Writer, ino int, name string, mode uint32, data []byte) error {
	nlink := 1
	if mode&0o170000 == 0o040000 {
		nlink = 2
	}
	h := fmt.Sprintf("070701%08X%08X%08X%08X%08X%08X%08X%08X%08X%08X%08X%08X%08X",
		ino, mode, 0, 0, nlink, 0, len(data), 0, 0, 0, 0, len(name)+1, 0)
	if _, err := io.WriteString(w, h+name+"\x00"+pad4(110+len(name)+1)); err != nil {
		return err
	}
	if _, err := w.Write(data); err != nil {
		return err
	}
	_, err := io.WriteString(w, pad4(len(data)))
	return err
}

func pad4(n int) string { return strings.Repeat("\x00", (4-n%4)%4) }
