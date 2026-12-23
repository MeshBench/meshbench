package linuxvm

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// CPIOEntry is one file or directory in an initramfs.
type CPIOEntry struct {
	Data []byte
	Mode uint32 // permission bits; a nil Data with Dir set is a directory
	Dir  bool
	Link string
}

// WriteCPIO writes files as the "newc" archive the kernel unpacks an
// initramfs from, parents before children.
func WriteCPIO(w io.Writer, files map[string]CPIOEntry) error {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	ino := 1
	for _, n := range names {
		e := files[n]
		mode := e.Mode
		switch {
		case e.Dir:
			mode |= 0o040000
		case e.Link != "":
			mode |= 0o120000
			e.Data = []byte(e.Link)
		default:
			mode |= 0o100000
		}
		if err := cpioRecord(w, ino, strings.TrimPrefix(n, "/"), mode, e.Data); err != nil {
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
