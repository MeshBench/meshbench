package plain

import (
	"io/fs"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// A folder that would not take a save, and a recording started on one, both
// answered in the operating system's own words.
func TestAFileThatCannotBeWrittenSaysWhereAndWhatToDo(t *testing.T) {
	path := filepath.Join("x", "a.json")
	for _, c := range []struct {
		err  error
		want string
	}{
		{&fs.PathError{Op: "open", Path: path, Err: syscall.EACCES}, "not allowed to write in x"},
		{&fs.PathError{Op: "write", Path: path, Err: syscall.ENOSPC}, "is full"},
		{&fs.PathError{Op: "open", Path: path, Err: syscall.ENOENT}, "no folder x"},
		{&fs.PathError{Op: "open", Path: path, Err: syscall.EISDIR}, "is a folder"},
	} {
		if got := NotWritten(path, c.err).Error(); !strings.Contains(got, c.want) || strings.Contains(got, "open ") {
			t.Errorf("%v became %q", c.err, got)
		}
	}
	if NotWritten(path, nil) != nil {
		t.Error("a file that was written is a failure")
	}
}
