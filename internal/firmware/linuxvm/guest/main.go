//go:build linux

// The guest's first process: it brings the machine up, then starts and stops
// the programs the host hands it. Built static, so the image needs nothing
// beside it but the C runtime the programs themselves link.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
)

func main() {
	if os.Getpid() == 1 {
		if err := bringUp(); err != nil {
			log.Printf("meshbench guest: %v", err)
		}
	}
	port, err := openPort(linuxvm.PortName)
	if err != nil {
		log.Fatalf("meshbench guest: %v", err)
	}
	a := &agent{mux: linuxvm.NewMux(port), procs: map[string]*proc{}}
	log.Printf("meshbench guest: ready")
	var ended time.Time
	for {
		// With no host the port reads as ended at once, over and over: before
		// one has connected, and for good once it has gone.
		began := time.Now()
		_ = a.mux.Run(port, a.control)
		if ended.IsZero() || time.Since(began) > time.Second {
			ended = time.Now()
		}
		if os.Getpid() == 1 && abandoned(a.heard.Load(), ended, time.Now()) {
			log.Printf("meshbench guest: the host has gone")
			_ = unix.Reboot(unix.LINUX_REBOOT_CMD_RESTART)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// hostGone is how long the port may read as ended before the host counts as
// gone rather than between two reads.
const hostGone = 5 * time.Second

// abandoned says whether the MeshBench that started this machine has gone.
// One that is killed outright stops nothing itself, and only Linux ends a
// child with its parent: anywhere else this machine ran on with nobody to
// stop it. heard is whether a host has ever spoken, and ended when the reads
// began to end at once; a host that is merely quiet leaves the read waiting.
func abandoned(heard bool, ended, now time.Time) bool {
	return heard && now.Sub(ended) > hostGone
}

type agent struct {
	mux   *linuxvm.Mux
	next  atomic.Uint32
	heard atomic.Bool
	mu    sync.Mutex
	procs map[string]*proc
}

type proc struct {
	cmd *exec.Cmd
	ln  net.Listener
}

func (a *agent) send(r linuxvm.Reply) {
	b, err := json.Marshal(r)
	if err == nil {
		_ = a.mux.Control(b)
	}
}

func (a *agent) control(p []byte) {
	a.heard.Store(true)
	var r linuxvm.Request
	if err := json.Unmarshal(p, &r); err != nil {
		a.send(linuxvm.Reply{Error: err.Error()})
		return
	}
	go a.send(a.do(r))
}

func (a *agent) do(r linuxvm.Request) linuxvm.Reply {
	out := linuxvm.Reply{ID: r.ID}
	var err error
	switch r.Op {
	case "put":
		err = put(r)
	case "start":
		out.PID, err = a.start(r)
	case "stop":
		err = a.stop(r.Name)
	case "ping":
	default:
		err = fmt.Errorf("no operation called %q", r.Op)
	}
	if err != nil {
		out.Error = err.Error()
	}
	return out
}

func put(r linuxvm.Request) error {
	if err := os.MkdirAll(filepath.Dir(r.Path), 0o755); err != nil {
		return err
	}
	tmp := r.Path + ".part"
	if err := os.WriteFile(tmp, r.Data, os.FileMode(r.Mode)); err != nil {
		return err
	}
	// Renamed over rather than written in place: a program still running the
	// old file keeps it, where a write would be refused as text busy.
	return os.Rename(tmp, r.Path)
}

func (a *agent) start(r linuxvm.Request) (int, error) {
	a.mu.Lock()
	_, busy := a.procs[r.Name]
	a.mu.Unlock()
	if busy {
		return 0, fmt.Errorf("%s is already running", r.Name)
	}
	if err := os.MkdirAll(r.Dir, 0o755); err != nil {
		return 0, err
	}
	// The node's bridge, as its program sees it: a port here, carried to the
	// host on a channel of its own.
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	go a.carry(r.Name, ln)
	cmd := exec.CommandContext(context.Background(), r.Path, r.Args...) //nolint:gosec // running what the host sent is this agent's whole job
	// The image keeps its C runtime apart, so a program finds it whichever
	// distribution's layout its loader was built for. Later entries win, so
	// the bridge named here replaces the host's.
	cmd.Env = append(r.Env, "LD_LIBRARY_PATH=/opt/meshbench/lib", "MESHBENCH_BRIDGE="+ln.Addr().String())
	cmd.Dir = r.Dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	tail := &tailBuf{}
	cmd.Stderr = tail
	if err := cmd.Start(); err != nil {
		_ = ln.Close()
		return 0, err
	}
	a.mu.Lock()
	a.procs[r.Name] = &proc{cmd: cmd, ln: ln}
	a.mu.Unlock()
	go func() {
		_ = cmd.Wait()
		_ = ln.Close()
		a.mu.Lock()
		delete(a.procs, r.Name)
		a.mu.Unlock()
		a.send(linuxvm.Reply{Event: "exit", Name: r.Name, Code: cmd.ProcessState.ExitCode(), Stderr: tail.String()})
	}()
	return cmd.Process.Pid, nil
}

// carry hands each connection the program makes to its bridge port to the
// host, on a channel of its own.
func (a *agent) carry(name string, ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		ch := uint16(a.next.Add(1))
		a.mux.Route(ch, c)
		a.send(linuxvm.Reply{Event: "open", Name: name, Chan: ch})
		go a.mux.Pump(ch, c)
	}
}

func (a *agent) stop(name string) error {
	a.mu.Lock()
	p := a.procs[name]
	a.mu.Unlock()
	if p == nil {
		return nil
	}
	return syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
}

// tailBuf keeps the last of what a program wrote to stderr: the one account
// of why it stopped.
type tailBuf struct {
	mu sync.Mutex
	b  []byte
}

func (t *tailBuf) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if n := len(t.b) - 4096; n > 0 {
		t.b = t.b[n:]
	}
	return len(p), nil
}

func (t *tailBuf) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.b)
}
