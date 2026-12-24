package resource

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// errToolInUse is an installed tool that cannot be moved because something is
// running from it. Only Windows refuses this.
var errToolInUse = errors.New("in use")

// moveFolder is the rename a tool is put in place and taken out by.
//
// Windows refuses to move a folder while a virus scanner is still reading what
// was just written in it, so it is asked again for a while. It is a variable
// so a test can stand in for a folder Windows will not let go of.
var moveFolder = func(from, to string, patience time.Duration) error {
	for wait := 100 * time.Millisecond; ; wait *= 2 {
		err := os.Rename(from, to)
		if err == nil || runtime.GOOS != "windows" || wait > patience {
			return err
		}
		time.Sleep(wait)
	}
}

// replaceFolder puts the tree at next where root is, or leaves root as it was.
//
// The old tree is moved aside first and deleted last. Deleting it in place
// stops at the first file a running emulator holds, with the ones before it
// already gone, and what is left starts and then cannot find its own parts.
func replaceFolder(name, next, root string) error {
	aside, err := setAside(name, root)
	if err != nil {
		return err
	}
	if err := moveFolder(next, root, 10*time.Second); err != nil {
		if aside != "" {
			_ = os.Rename(aside, root)
		}
		return err
	}
	if aside != "" {
		_ = os.RemoveAll(filepath.Dir(aside))
	}
	return nil
}

// removeFolder deletes an installed tree whole, or refuses and leaves it.
func removeFolder(name, root string) error {
	aside, err := setAside(name, root)
	if err != nil || aside == "" {
		return err
	}
	return os.RemoveAll(filepath.Dir(aside))
}

// heldOpen is Windows refusing a folder because a program in it is running or
// a file in it is open. It says so in two ways: access denied for the program,
// and a sharing violation, its error 32, for the folder the program was
// started in.
func heldOpen(err error) bool {
	var no syscall.Errno
	return os.IsPermission(err) ||
		runtime.GOOS == "windows" && errors.As(err, &no) && no == 32
}

func inUse(name string) error {
	return fmt.Errorf("%s is %w by a running board, so it was left as it is: "+
		"stop the boards that use it, then try again", name, errToolInUse)
}

// openToWrite is how a file is asked whether a program is running from it. It
// is a variable so a test can stand in for one that is.
var openToWrite = func(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0) //nolint:gosec // a file of a tool MeshBench installed
	if err != nil {
		return err
	}
	return f.Close()
}

// programRunning is whether a program, or a library one has loaded, is running
// from under root. Only Windows holds such a file: it answers a request to
// write to one with a sharing violation, its error 32.
func programRunning(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil //nolint:nilerr // what cannot be read is left for the move itself to judge
		}
		if ext := strings.ToLower(filepath.Ext(path)); ext != ".exe" && ext != ".dll" {
			return nil
		}
		var no syscall.Errno
		if errors.As(openToWrite(path), &no) && no == 32 {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// setAside moves an installed tree into a folder of its own beside it and says
// where, or "" when there was nothing there.
func setAside(name, root string) (string, error) {
	if _, err := os.Lstat(root); os.IsNotExist(err) {
		return "", nil
	}
	// Asked before anything moves: Windows moves some folders with a program
	// running in them, and then will not let go of that program's files.
	if programRunning(root) {
		return "", inUse(name)
	}
	hold, err := os.MkdirTemp(filepath.Dir(root), ".replaced-")
	if err != nil {
		return "", err
	}
	aside := filepath.Join(hold, filepath.Base(root))
	if err := moveFolder(root, aside, time.Second); err != nil {
		_ = os.Remove(hold)
		if heldOpen(err) {
			return "", inUse(name)
		}
		return "", err
	}
	return aside, nil
}
