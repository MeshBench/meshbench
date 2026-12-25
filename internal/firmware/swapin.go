package firmware

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// asidePrefix marks a build that was running when a newer one took its name.
// The dot keeps it out of the library, which lists what a node can be given.
const asidePrefix = ".replaced-"

// rename is os.Rename, which a test stands in for: only Windows refuses to
// replace a program that is running, and the rule matters on every machine
// that might edit this.
var rename = os.Rename

// SwapIn moves a new build into place over the one there, running or not.
//
// Windows will not replace a program that is running but does let it be
// renamed, so the running copy is moved aside first and the node on it is left
// undisturbed. A copy set aside goes the next time something is swapped in,
// once nothing runs it.
func SwapIn(tmp, dst string) error {
	dir := filepath.Dir(dst)
	sweepAside(dir)
	first := rename(tmp, dst)
	if first == nil {
		return nil
	}
	f, err := os.CreateTemp(dir, asidePrefix+"*")
	if err != nil {
		return first
	}
	aside := f.Name()
	_ = f.Close()
	_ = os.Remove(aside)
	if err := rename(dst, aside); err != nil {
		return fmt.Errorf("firmware: %s is in use, so stop the nodes running it first: %w", filepath.Base(dst), first)
	}
	if err := rename(tmp, dst); err != nil {
		_ = rename(aside, dst)
		return err
	}
	_ = os.Remove(aside) // refused while it runs: the next sweep has it
	return nil
}

// sweepAside removes copies set aside earlier. One still running refuses, and
// waits for the next time.
func sweepAside(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), asidePrefix) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
