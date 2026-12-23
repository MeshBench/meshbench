package firmware

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	startsAProgram = regexp.MustCompile(`exec\.Command(Context)?\(`)
	hidesTheWindow = regexp.MustCompile(`HideConsole\(`)
	// StartChild, or the emulators' own call of it, hides whatever it is given.
	startsAsAChild = regexp.MustCompile(`StartChild\(cmd\)|startProcess\(cmd\)`)
)

// Every program the application starts says what happens to its window, because
// on Windows the default is a terminal flashing up over the workbench. Counted
// a file at a time, outside those Windows never builds: a new launch without the call is one more than the calls.
func TestEveryProgramStartedHidesItsTerminal(t *testing.T) {
	root := filepath.Join("..", "..", "internal")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// The guest runs inside the Linux virtual machine, which has no screen.
		if d.IsDir() && filepath.Base(path) == "guest" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "_other.go") {
			return nil
		}
		src, err := os.ReadFile(path) //nolint:gosec // this repository's own source
		if err != nil {
			return err
		}
		starts := len(startsAProgram.FindAll(src, -1))
		hides := len(hidesTheWindow.FindAll(src, -1))
		if starts > hides && !startsAsAChild.Match(src) {
			t.Errorf("%s starts %d programs and hides %d terminals: wrap the command in firmware.HideConsole", path, starts, hides)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
