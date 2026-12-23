package study

import (
	"io/fs"
	"strings"
	"syscall"
	"testing"
)

// A folder that would not take a save answered in the operating system's own
// words, which name a call and not what to do about it.
func TestAFolderThatWillNotTakeASaveIsNamed(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{&fs.PathError{Op: "open", Path: "/x/a.json", Err: syscall.EACCES}, "not allowed to write in /x"},
		{&fs.PathError{Op: "write", Path: "/x/a.json", Err: syscall.ENOSPC}, "is full"},
		{&fs.PathError{Op: "open", Path: "/x/a.json", Err: syscall.ENOENT}, "no folder /x"},
	} {
		got := notWritten("/x", c.err)
		if !strings.Contains(got.Error(), c.want) || strings.Contains(got.Error(), "permission denied") {
			t.Errorf("%v became %q", c.err, got)
		}
	}
}

// The window's recovery copy writes where it is told and leaves no half file.
func TestACopyNeedsAWholePath(t *testing.T) {
	st, _ := aStudy(t)
	if _, err := st.Do(t.Context(), "project.copy", "a.json"); err == nil {
		t.Error("a relative path was written somewhere")
	}
}
