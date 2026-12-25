package linuxvm

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// Node is one Linux build running in the shared VM, as a firmware backend.
type Node struct {
	Name   string
	Path   string // the build on this computer
	Launch firmware.LinuxLaunch
	Radio  firmware.LinuxRadio
	Seed   uint32
	Log    io.Writer // closed when the program has gone, where it can be

	mu      sync.Mutex
	vm      *VM
	pid     int
	exited  chan struct{}
	exitErr error
	stderr  string
}

// Kind is native: what runs is a build for a computer, lockstepped by the
// same bridge, not a board image under an emulator.
func (n *Node) Kind() string { return "native" }

// OnTerminal says the program reads its commands as one in a terminal does.
func (n *Node) OnTerminal() bool        { return true }
func (n *Node) HasConsole() bool        { return true }
func (n *Node) ConsoleIn() io.Writer    { return nil }
func (n *Node) Exited() <-chan struct{} { n.mu.Lock(); defer n.mu.Unlock(); return n.exited }
func (n *Node) StderrTail() string      { n.mu.Lock(); defer n.mu.Unlock(); return n.stderr }
func (n *Node) PID() int                { n.mu.Lock(); defer n.mu.Unlock(); return n.pid }
func (n *Node) ExitError() error        { n.mu.Lock(); defer n.mu.Unlock(); return n.exitErr }

// Start copies the build into the guest, under its checksum so a changed
// build is never mistaken for the old one, and starts it pointed at the
// bridge as the guest sees the host.
func (n *Node) Start(ctx context.Context, bridgeAddr string) error {
	if err := n.Launch.Check(); err != nil {
		return err
	}
	vm, err := Shared(ctx)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(n.Path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	bin := "/n/bin/" + hex.EncodeToString(sum[:8])
	if err := vm.Put(bin, data, 0o755); err != nil {
		return fmt.Errorf("copy %s into the Linux VM: %w", n.Name, err)
	}
	dir := "/n/" + strings.NewReplacer("/", "_", " ", "_").Replace(n.Name)
	// The bridge the program is told is replaced by the agent with its own
	// port for this node, which it carries to bridgeAddr here.
	args, env := n.Launch.Command(n.Radio, dir, bridgeAddr, GuestPreload, n.Seed)
	pid, exit, err := vm.Start(n.Name, bin, args, env, dir, bridgeAddr)
	if err != nil {
		return fmt.Errorf("start %s in the Linux VM: %w", n.Name, err)
	}
	exited := make(chan struct{})
	n.mu.Lock()
	n.vm, n.pid, n.exited, n.exitErr = vm, pid, exited, nil
	n.mu.Unlock()
	go func() {
		r := <-exit
		n.mu.Lock()
		n.stderr, n.exitErr = r.Stderr, fmt.Errorf("exit status %d", r.Code)
		n.pid = 0
		n.mu.Unlock()
		if n.Log != nil && r.Stderr != "" {
			_, _ = io.WriteString(n.Log, r.Stderr)
		}
		firmware.CloseLog(n.Log)
		close(exited)
	}()
	return nil
}

// Stop ends the program; the VM stays up for the next start.
func (n *Node) Stop() error {
	n.mu.Lock()
	vm := n.vm
	n.mu.Unlock()
	if vm == nil {
		return nil
	}
	err := vm.Stop(n.Name)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
