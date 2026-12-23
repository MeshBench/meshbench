// The native firmware backend: MeshCore compiled for this host, run as a child
// process. The peer of the emulated backend - same Backend interface, a real
// binary instead of an emulated MCU.
package native

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// Native runs MeshCore compiled for this host, as a child process.
type Native struct {
	// Path is the binary. Empty means resolve it with firmware.FindNative.
	Path string

	// Role is the MeshCore application this node runs — a directory name under
	// MeshCore's examples/. Empty means firmware.DefaultRole.
	//
	// This is the only thing that decides what kind of node this is. There is no
	// enum of node types here on purpose: when upstream ships something new, it
	// is a string that already works rather than a case to add.
	Role string

	// Seed makes key generation and any firmware-side randomness reproducible.
	// Without it a native node picks a different identity every run and no two
	// runs of the same scenario are comparable.
	Seed uint64

	// SF, BandwidthKHz and CodingRate are the node's LoRa settings. Zero values
	// leave the binary's own defaults in place.
	SF           int
	BandwidthKHz float64
	CodingRate   int

	// WorkDir is the node's filesystem: the directory its identity, prefs and
	// ACL land in. Every node needs its own. The repeater application persists
	// its identity to "flash" on first boot, and three hundred processes
	// sharing a working directory all loaded the first one's key — a mesh of
	// clones, in which every node drops every packet as its own echo and
	// nothing is ever relayed.
	WorkDir string

	// Linux, where set, is a program built for a Linux board rather than for
	// MeshBench's bridge: it is started with Linux's arguments under the
	// preload library, and FreqMHz joins the radio settings it is told.
	Linux   *firmware.LinuxLaunch
	FreqMHz float64

	// Log receives the node's stderr. Nil discards it. The firmware's own
	// diagnostics are the only window into a native node, so a scenario that
	// misbehaves is much easier to explain with this attached.
	Log io.Writer

	mu  sync.Mutex
	cmd *exec.Cmd
	// exited closes once cmd.Wait has returned, whichever of Stop or a crash
	// caused it - the one signal both need, so Wait is only ever called
	// once. cmd.Wait called a second time is undefined.
	exited chan struct{}
	// waitErr is what cmd.Wait said, kept because it is the only account
	// anything has of how a node ended. Read only after exited is closed.
	waitErr error
	// workLock claims WorkDir for as long as this process might still be
	// touching it. Held past the kill in Stop, not just past Start: the
	// process may still be writing flash.bin or radio.sock right up until
	// cmd.Wait actually returns, and releasing any earlier lets a second
	// node in on top of the first before it is safe.
	workLock *firmware.WorkDirLock
	// exitCode is the process's exit status, read from cmd.ProcessState once
	// cmd.Wait has returned. Kept apart from waitErr because Wait itself
	// returns nil on a clean exit, and ExitError has to describe that exit
	// too - a process that left before attaching is the finding, whatever its
	// status was.
	exitCode int
	// tail is the child's stderr, bounded, kept regardless of whether Log is
	// set - the one account of why a process could not even start when
	// nobody happened to be watching its output.
	tail *stderrTail
}

func (n *Native) Kind() string { return "native" }

// OnTerminal says a build for a Linux board reads its commands as a program in
// a terminal does. A build for this simulator reads a serial port.
func (n *Native) OnTerminal() bool { return n.Linux != nil }

// The shim built into the native firmware implements the console frames.
func (n *Native) HasConsole() bool { return true }

// Native nodes answer console frames on the bridge, so there is no separate
// port to hand back.
func (n *Native) ConsoleIn() io.Writer { return nil }

// PID is the operating system process, or zero if it is not running.
//
// Exposed so an interface can say what a node costs. With 154 of these on one
// machine, "which node is using the memory" is a question somebody asks well
// before they ask anything about radio - from a panel on the frame thread,
// while the engine is starting and stopping nodes on goroutines of its own.
// Under the lock for that reason: both writers hold it, and a read that did
// not was a race the detector reports and a torn read reports as a process
// belonging to a node that has none.
func (n *Native) PID() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.cmd == nil || n.cmd.Process == nil {
		return 0
	}
	return n.cmd.Process.Pid
}

// args is the child's command line.
//
// The seed goes down as its low 32 bits. That is all the firmware ever read:
// the bridge parses --seed with strtoul into a uint32_t, and where a long is
// 64 bits the cast keeps the low word. Where a long is 32 bits - every Windows
// target - strtoul saturates at ULONG_MAX instead, so every node whose seed
// was above 2^32 was seeded 0xFFFFFFFF, and 57 of 58 nodes booted with one
// identity, private key included. Node 0's seed is the run seed, which fits,
// and was the one node apart. Masking here gives every platform the low
// word Linux and macOS always had, so no identity changes where the mesh
// already worked, and the published binaries need no rebuild to be right.
func (n *Native) args(bridgeAddr string) []string {
	args := []string{"--bridge", bridgeAddr, "--seed", fmt.Sprint(uint32(n.Seed))}
	if n.SF != 0 {
		args = append(args, "--sf", fmt.Sprint(n.SF))
	}
	if n.BandwidthKHz != 0 {
		args = append(args, "--bw-khz", strconv.FormatFloat(n.BandwidthKHz, 'f', -1, 64))
	}
	if n.CodingRate != 0 {
		args = append(args, "--cr", fmt.Sprint(n.CodingRate))
	}
	return args
}

// command is the child, as a native build or as a Linux one is started.
func (n *Native) command(ctx context.Context, path, bridgeAddr string) (*exec.Cmd, error) {
	if n.Linux == nil {
		return exec.CommandContext(ctx, path, n.args(bridgeAddr)...), nil
	}
	if err := n.Linux.Check(); err != nil {
		return nil, err
	}
	preload, err := firmware.PreloadLibrary()
	if err != nil {
		return nil, err
	}
	radio := firmware.LinuxRadio{FreqMHz: n.FreqMHz, BandwidthKHz: n.BandwidthKHz, SF: n.SF, CodingRate: n.CodingRate}
	args, env := n.Linux.Command(radio, n.WorkDir, bridgeAddr, preload, uint32(n.Seed))
	cmd := exec.CommandContext(ctx, path, args...) //nolint:gosec // the build the operator pinned, with the arguments it asked for
	cmd.Env = append(os.Environ(), env...)
	return cmd, nil
}

func (n *Native) Start(ctx context.Context, bridgeAddr string) (err error) {
	path, err := firmware.FindNative(n.Path, n.Role)
	if err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.cmd != nil {
		return errors.New("firmware: native node already started")
	}
	cmd, err := n.command(ctx, path, bridgeAddr)
	if err != nil {
		return err
	}
	// The same attributes the emulated backend gives its children: a
	// parent-death signal where the platform has one, and no console window
	// on Windows, where every node is a console program and a national
	// network would otherwise open several hundred of them.
	cmd.SysProcAttr = firmware.ChildProcAttr()
	if n.WorkDir != "" {
		lock, lerr := firmware.LockWorkDir(n.WorkDir)
		if lerr != nil {
			return lerr
		}
		// Released on any path out of Start that is not a running node: a
		// launch that fails to claim the directory but keeps the lock leaves
		// nothing running and nothing able to try again either.
		defer func() {
			if err != nil {
				_ = lock.Release()
			}
		}()
		n.workLock = lock
		cmd.Dir = n.WorkDir
	}
	// The kernel kills the child if this process dies — any way it dies. The
	// graceful path still closes the bridge and waits; this is for the paths
	// that never reach it, which left three hundred orphans running after a
	// killed workbench.
	cmd.SysProcAttr = firmware.ChildProcAttr()
	// The tail always gets a copy, whether or not the caller gave this node a
	// log: the engine's own log is a file that may never be opened, and a
	// child that dies before anyone reads anything back still leaves the one
	// line that explains it nowhere else.
	tail := &stderrTail{}
	n.tail = tail
	if n.Log != nil {
		cmd.Stderr = io.MultiWriter(tail, n.Log)
	} else {
		cmd.Stderr = tail
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("firmware: launch %s: %w", path, err)
	}
	n.cmd = cmd
	// Waited on from here, not from Stop - a crash needs reaping exactly as
	// much as a graceful exit does, and does not wait for anyone to ask.
	// Left to Stop alone, a process that died on its own during a run stayed
	// a zombie until the engine closed, which on a scenario nobody stops for
	// a while is indistinguishable from a leak - and cmd.Wait must only be
	// called once per process, so this is the only place that ever does.
	exited := make(chan struct{})
	n.exited, n.waitErr = exited, nil
	go func() {
		err := cmd.Wait()
		n.mu.Lock()
		n.waitErr = err
		if cmd.ProcessState != nil {
			n.exitCode = cmd.ProcessState.ExitCode()
		}
		n.mu.Unlock()
		close(exited)
	}()
	return nil
}

// Exited closes once the firmware process has gone, whatever took it - a
// crash, Stop, or a launch that produced a process only long enough to leave
// one. A caller that needs to know why waits for it and then reads
// ExitError; a caller that only needs the fact selects on it directly.
func (n *Native) Exited() <-chan struct{} {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.exited
}

// ExitError describes how the process ended, once Exited has closed - nil
// before that. Unlike Stop's own account, this does not read a clean exit as
// success: a process that left before anything ever attached to it is the
// finding regardless of its status, so a status of zero is reported as
// plainly as any other.
func (n *Native) ExitError() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	select {
	case <-n.exited:
	default:
		return nil
	}
	if n.waitErr != nil {
		return n.waitErr
	}
	return fmt.Errorf("exit status %d", n.exitCode)
}

// StderrTail is the last of what the process wrote to stderr, whatever
// Node.Log received as well. Bounded, so a chatty node cannot grow it
// without limit - and it is the loader's own rejection of a binary this
// machine cannot run, most of the time this is worth reading at all.
func (n *Native) StderrTail() string {
	n.mu.Lock()
	t := n.tail
	n.mu.Unlock()
	if t == nil {
		return ""
	}
	return t.String()
}

func (n *Native) Stop() error {
	n.mu.Lock()
	cmd, exited, lock := n.cmd, n.exited, n.workLock
	n.cmd = nil
	n.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	// Released only once the process is confirmed gone, not as soon as Stop is
	// called: a node still being killed or still stuck in cmd.Wait may still be
	// touching WorkDir, and letting a second node in on top of it is the exact
	// corruption the lock exists to prevent.
	release := func() {
		if lock == nil {
			return
		}
		_ = lock.Release()
		n.mu.Lock()
		n.workLock = nil
		n.mu.Unlock()
	}
	// The bridge has already been closed, so the node should be on its way out
	// under its own steam; give it long enough to write its closing line before
	// taking that away from it.
	select {
	case <-exited:
		// However it ended, it ended by itself, so what cmd.Wait said is the
		// node's own account of it and the only one there will ever be.
		release()
		return n.howItEnded()
	case <-time.After(gracePeriod):
	}
	// Past here the node is being killed, and cmd.Wait will report that kill.
	// Reporting it back would blame the node for what this function did to it.
	_ = cmd.Process.Kill()
	// Bounded, like the grace period before it.
	//
	// Killing a process is not the end of waiting for one. cmd.Wait waits for
	// the goroutine os/exec uses to copy the node's output as well as for the
	// process, and that writer is the caller's: the engine hands every native
	// node a file on whatever filesystem the operator keeps their cache on, and
	// a stalled mount is a write that never returns. So the wait after the kill
	// outlived the process it was waiting for, with no deadline at all, and
	// took the whole teardown with it.
	//
	// Reported rather than absorbed. A node this backend can no longer account
	// for is somebody's next question, and returning nil for it says the
	// opposite.
	select {
	case <-exited:
		release()
		return nil
	case <-time.After(reapPeriod):
		// The lock stays held: whatever is still touching WorkDir has not been
		// confirmed gone, so releasing it here would trade a hang for exactly
		// the silent corruption it exists to rule out.
		return fmt.Errorf("firmware: native node %d has not been reaped %v after being killed; "+
			"either the process or the writer taking its output is stuck", cmd.Process.Pid, reapPeriod)
	}
}

// howItEnded turns what cmd.Wait said into what the caller is told.
//
// The whole reason it is kept. A node that fell over and a node that was asked
// to stop are different findings, and discarding Wait's error made them the
// same one: a repeater that dies at minute three of a two-hour run leaves a
// mesh with a hole in it, every result after that is about a different network
// from the one the scenario describes, and nothing anywhere said so.
func (n *Native) howItEnded() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.waitErr == nil {
		return nil
	}
	return fmt.Errorf("firmware: the native node stopped on its own: %w", n.waitErr)
}

// Long enough for a node to notice a closed socket and flush, short enough that
// a hung node does not stall a scenario tearing down a hundred of them.
const gracePeriod = 2 * time.Second

// reapPeriod is how long the kill is given to take effect. It exists only so
// that a teardown ends, and a node that is behaving never reaches it.
const reapPeriod = 5 * time.Second

// IdentityPath is where this node keeps its keypair, or "" if it has no
// filesystem yet.
//
// Exported so a harness can check that two nodes are actually different nodes.
// A repeater drops an advert it believes it sent itself, so a test whose sender
// and receiver share a key measures nothing and reports it as a board that will
// not forward - which is exactly the shape of a real fault and wastes days.
func (n *Native) IdentityPath() string {
	if n.WorkDir == "" {
		return ""
	}
	return filepath.Join(n.WorkDir, "_main.id")
}
