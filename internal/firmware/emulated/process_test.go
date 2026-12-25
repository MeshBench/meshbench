package emulated

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func started(t *testing.T, name string, args ...string) *process {
	t.Helper()
	p, err := startProcess(exec.Command(name, args...))
	if err != nil {
		t.Skipf("no %s on this machine: %v", name, err)
	}
	t.Cleanup(func() { _ = p.cmd.Process.Kill(); <-p.exited })
	return p
}

// reap returns once the process has gone, which is the ordinary case and the
// one every board probe depends on completing at all.
func TestReapReturnsOnceTheProcessHasGone(t *testing.T) {
	if err := started(t, "true").reap(5 * time.Second); err != nil {
		t.Fatalf("a process that exited on its own was reported unreaped: %v", err)
	}
}

// A period is a period. Genuinely unreapable is a process blocked on a stalled
// disk, which a test cannot produce; one that has not exited yet takes the
// same path, and proves the deadline is real.
func TestReapGivesUpAtThePeriod(t *testing.T) {
	p := started(t, "sleep", "5")
	start := time.Now()
	if err := p.reap(50 * time.Millisecond); err == nil {
		t.Fatal("a still-running process was reported reaped")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("reap took %v to give up on a 50ms period", elapsed)
	}
}

// An emulator that refuses its arguments and exits is an answer at once, with
// its own reason, rather than a board that never connected.
func TestAnEmulatorThatGivesUpSaysWhy(t *testing.T) {
	dir := t.TempDir()
	const reason = "network backend 'user' is not compiled into this binary"
	if err := os.WriteFile(filepath.Join(dir, emulatorLogName), []byte(reason+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := &EmulatedNode{Dir: dir, qemu: started(t, "false")}
	select {
	case <-e.Exited():
	case <-time.After(5 * time.Second):
		t.Fatal("an emulator that exited was never reported")
	}
	if err := e.ExitError(); err == nil || !strings.Contains(err.Error(), "the emulator stopped") {
		t.Errorf("how it went: %v", err)
	}
	if got := e.StderrTail(); got != reason {
		t.Errorf("its last words were %q", got)
	}
}

// A board that is not running has nothing to report, and a wait on it is not
// answered by the last run's exit.
func TestAStoppedBoardHasNoExit(t *testing.T) {
	e := &EmulatedNode{Dir: t.TempDir()}
	select {
	case <-e.Exited():
		t.Error("a board with no emulator said its emulator had gone")
	default:
	}
	if err := e.ExitError(); err != nil {
		t.Errorf("a board with no emulator gave an exit: %v", err)
	}
}
