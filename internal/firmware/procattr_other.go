//go:build !linux && !windows

package firmware

import (
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"sync"
)

// watcher is a shell that outlives this process by a moment. It is told of
// each child as it starts and waits for its input to end, which it does when
// this process goes, however it goes. macOS has no parent-death signal, and an
// emulator left behind holds a processor core until somebody finds it.
//
// It ends only a process that is still the program it was told of and has lost
// its parent, since a number can be given to somebody else's by then.
var watcher = sync.OnceValue(func() io.Writer {
	cmd := exec.Command("/bin/sh", "-c", watchScript)
	in, err := cmd.StdinPipe()
	if err != nil || cmd.Start() != nil {
		return nil
	}
	go func() { _ = cmd.Wait() }()
	return in
})

const watchScript = `trap '' INT TERM HUP
all=
while read -r pid name; do all="$all$pid $name
"; done
printf %s "$all" | while read -r pid name; do
  set -- $(ps -o ppid=,comm= -p "$pid")
  [ "$1" = 1 ] && [ "${2##*/}" = "$name" ] && kill -9 "$pid"
done`

// StartChild starts a program that must not outlive this one. A child that
// cannot be watched still runs: Stop ends it on every ordinary way out.
func StartChild(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	if w := watcher(); w != nil {
		_, _ = fmt.Fprintf(w, "%d %s\n", cmd.Process.Pid, filepath.Base(cmd.Path))
	}
	return nil
}
