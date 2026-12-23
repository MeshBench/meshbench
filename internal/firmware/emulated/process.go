package emulated

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// process is a running emulator, waited on from the moment it starts so that
// one which gives up by itself is known about at once.
type process struct {
	cmd *exec.Cmd
	// exited closes once the emulator has gone, and err is how it went.
	exited chan struct{}
	err    error
}

// startProcess starts an emulator and the one wait it is allowed.
func startProcess(cmd *exec.Cmd) (*process, error) {
	if err := firmware.StartChild(cmd); err != nil {
		return nil, fmt.Errorf("firmware: starting the emulator: %w", err)
	}
	p := &process{cmd: cmd, exited: make(chan struct{})}
	go func() {
		p.err = cmd.Wait()
		close(p.exited)
	}()
	return p, nil
}

// reapPeriod is how long a killed process is given to actually exit. It
// exists only so that a teardown ends; a node behaving normally never reaches
// it, and one that does is reported rather than waited on for ever.
const reapPeriod = 5 * time.Second

// reap waits for an already-killed emulator to exit, and reports one that
// never did.
//
// SIGKILL does not make a process disappear the instant it is sent: a process
// blocked on a stalled disk or network write is in the kernel's own
// uninterruptible state and only dies once that write returns. Waiting for it
// without a deadline took the whole teardown down with it.
//
// period is a parameter so a test can ask this to give up in milliseconds.
func (p *process) reap(period time.Duration) error {
	select {
	case <-p.exited:
		return nil
	case <-time.After(period):
		return fmt.Errorf("firmware: process %d has not been reaped %v after being killed",
			p.cmd.Process.Pid, period)
	}
}

// Exited closes once the emulator has gone, whatever took it. A node with
// none running answers with a channel that never closes.
func (e *EmulatedNode) Exited() <-chan struct{} {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.qemu == nil {
		return nil
	}
	return e.qemu.exited
}

// ExitError is how the emulator went, once Exited has closed.
func (e *EmulatedNode) ExitError() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.qemu == nil {
		return nil
	}
	select {
	case <-e.qemu.exited:
	default:
		return nil
	}
	if e.qemu.err == nil {
		return fmt.Errorf("the emulator stopped by itself")
	}
	return fmt.Errorf("the emulator stopped: %w", e.qemu.err)
}

// lastWords is how much of the emulator's log a failed start quotes.
const lastWords = 600

// StderrTail is the last of what the emulator said.
func (e *EmulatedNode) StderrTail() string {
	log, err := e.EmulatorLog()
	if err != nil {
		return ""
	}
	if len(log) > lastWords {
		log = log[len(log)-lastWords:]
	}
	return strings.TrimSpace(string(log))
}
