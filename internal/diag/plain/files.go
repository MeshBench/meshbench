package plain

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"syscall"
)

// NotWritten is why a file somebody named could not be written, in words, or
// nil when it was. The system's own words name a call and not what to do.
func NotWritten(path string, err error) error {
	dir := filepath.Dir(path)
	switch {
	case err == nil:
		return nil
	case DiskFull(err):
		return fmt.Errorf("the disk %s is on is full; make some room, or save it somewhere else", dir)
	case errors.Is(err, fs.ErrPermission) || strings.Contains(err.Error(), "read-only"):
		return fmt.Errorf("MeshBench is not allowed to write in %s; save it somewhere else", dir)
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("there is no folder %s to save it in", dir)
	case errors.Is(err, syscall.EISDIR):
		return fmt.Errorf("%s is a folder; give the file a name of its own", path)
	}
	return err
}
