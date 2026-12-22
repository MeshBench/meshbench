package linuxvm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

const (
	// EnvForce runs Linux builds in the VM on a Linux computer too, which is
	// how the VM is tested where it is not otherwise needed.
	EnvForce = "MESHBENCH_LINUX_VM"
)

// Wanted reports whether Linux builds run in the VM on this computer.
func Wanted() bool { return runtime.GOOS != "linux" || os.Getenv(EnvForce) != "" }

// VM is one running guest and the connection to its agent.
type VM struct {
	cmd *exec.Cmd
	mux *Mux

	mu      sync.Mutex
	next    int
	pending map[int]chan Reply
	exits   map[string]chan Reply
	bridges map[string]string // node to the bridge its program reaches
	dead    error
}

var (
	sharedMu sync.Mutex
	shared   *VM
)

// Shared is the bench's VM, started the first time a Linux node needs it.
// Kept running after that: booting one costs seconds, a node starts often.
func Shared(ctx context.Context) (*VM, error) {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if shared != nil && shared.alive() {
		return shared, nil
	}
	vm, err := boot(ctx)
	if err != nil {
		return nil, err
	}
	shared = vm
	return vm, nil
}

// Parts finds QEMU and the image by the lookup every emulator tool is found
// by, and says which is missing and where it looked.
func Parts() (qemu, image string, err error) {
	if qemu, err = emulated.FindTool("qemu-system-x86_64"); err != nil {
		return "", "", err
	}
	if image, err = emulated.FindTool("linux-vm"); err != nil {
		return "", "", err
	}
	// The override names the directory; the lookup finds the file in it.
	if st, e := os.Stat(image); e == nil && !st.IsDir() {
		image = filepath.Dir(image)
	}
	return qemu, image, nil
}

// accelerators are tried in turn, the first the machine has winning, and the
// last is QEMU's own translation, slow but everywhere. A Mac has none to try:
// its hypervisor runs a guest of its own architecture, and the guest is x86.
var accelerators = map[string][]string{
	"linux":   {"kvm", "tcg"},
	"windows": {"whpx", "tcg"},
	"darwin":  {"tcg"},
}

func boot(ctx context.Context) (*VM, error) {
	qemu, image, err := Parts()
	if err != nil {
		return nil, err
	}
	port, err := freePort(ctx)
	if err != nil {
		return nil, err
	}
	initrd, err := withAgent(image)
	if err != nil {
		return nil, fmt.Errorf("prepare the Linux VM: %w", err)
	}
	args := []string{
		"-machine", "q35", "-cpu", "max", "-m", "512", "-smp", fmt.Sprint(min(4, runtime.NumCPU())),
		"-display", "none", "-serial", "null", "-monitor", "none", "-nodefaults", "-no-user-config",
		"-kernel", filepath.Join(image, "vmlinuz"), "-initrd", initrd,
		"-append", "console=ttyS0 quiet panic=-1",
		// The guest restarts to end itself, when this program has gone or it
		// has crashed, and QEMU ends with it.
		"-no-reboot",
		// The one channel into the guest: QEMU listens, MeshBench connects.
		"-chardev", fmt.Sprintf("socket,id=mb,host=127.0.0.1,port=%d,server=on,wait=off", port),
		"-device", "virtio-serial-pci", "-device", "virtserialport,chardev=mb,name=" + PortName,
	}
	for _, a := range accelerators[runtime.GOOS] {
		args = append(args, "-accel", a)
	}
	cmd := exec.CommandContext(context.WithoutCancel(ctx), qemu, args...) //nolint:gosec // the emulator the resource manager fetched
	cmd.SysProcAttr = firmware.ChildProcAttr()
	var stderr tail
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start the Linux VM: %w", err)
	}
	vm := &VM{cmd: cmd, pending: map[int]chan Reply{}, exits: map[string]chan Reply{},
		bridges: map[string]string{}}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	if err := vm.connect(ctx, port, exited); err != nil {
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("%w%s", err, stderr.said())
	}
	return vm, nil
}

// connect waits for the agent to answer. QEMU takes the connection as soon as
// it is listening, long before the guest has booted, so a connection alone
// proves nothing: a ping answered does.
func (vm *VM) connect(ctx context.Context, port int, exited <-chan struct{}) error {
	deadline := time.Now().Add(90 * time.Second)
	var c net.Conn
	for c == nil {
		if time.Now().After(deadline) {
			return errors.New("the Linux VM's channel never opened")
		}
		select {
		case <-exited:
			return errors.New("the Linux VM stopped while it was starting")
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		d := net.Dialer{Timeout: time.Second}
		c, _ = d.DialContext(ctx, "tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if c == nil {
			time.Sleep(200 * time.Millisecond)
		}
	}
	vm.mux = NewMux(c)
	go vm.read(c)
	for time.Now().Before(deadline) {
		select {
		case <-exited:
			return errors.New("the Linux VM stopped while it was starting")
		default:
		}
		if _, err := vm.call(Request{Op: "ping"}, 2*time.Second); err == nil {
			return nil
		}
	}
	return errors.New("the Linux VM did not answer within 90 seconds")
}

func (vm *VM) read(c net.Conn) {
	err := vm.mux.Run(c, vm.control)
	vm.mu.Lock()
	vm.dead = fmt.Errorf("the Linux VM's channel closed: %w", err)
	vm.mu.Unlock()
}

func (vm *VM) control(p []byte) {
	var r Reply
	if json.Unmarshal(p, &r) != nil {
		return
	}
	vm.mu.Lock()
	defer vm.mu.Unlock()
	switch r.Event {
	case "exit":
		if ch := vm.exits[r.Name]; ch != nil {
			ch <- r
			delete(vm.exits, r.Name)
		}
	case "open":
		go vm.join(r.Chan, vm.bridges[r.Name])
	default:
		if ch := vm.pending[r.ID]; ch != nil {
			ch <- r
			delete(vm.pending, r.ID)
		}
	}
}

// join connects a program's bridge connection, arriving on channel ch, to the
// engine's bridge.
func (vm *VM) join(ch uint16, bridge string) {
	var d net.Dialer
	c, err := d.DialContext(context.Background(), "tcp", bridge)
	if err != nil {
		_ = vm.mux.Close(ch)
		return
	}
	if tc, ok := c.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
	}
	vm.mux.Route(ch, c)
	vm.mux.Pump(ch, c)
}

func (vm *VM) alive() bool {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	return vm.dead == nil && vm.cmd.ProcessState == nil
}

func (vm *VM) call(r Request, wait time.Duration) (Reply, error) {
	vm.mu.Lock()
	if vm.dead != nil {
		vm.mu.Unlock()
		return Reply{}, vm.dead
	}
	vm.next++
	r.ID = vm.next
	ch := make(chan Reply, 1)
	vm.pending[r.ID] = ch
	vm.mu.Unlock()
	b, err := json.Marshal(r)
	if err == nil {
		err = vm.mux.Control(b)
	}
	if err != nil {
		return Reply{}, err
	}
	select {
	case rep := <-ch:
		if rep.Error != "" {
			return rep, errors.New(rep.Error)
		}
		return rep, nil
	case <-time.After(wait):
		vm.mu.Lock()
		delete(vm.pending, r.ID)
		vm.mu.Unlock()
		return Reply{}, fmt.Errorf("the Linux VM did not answer %s", r.Op)
	}
}

// Put copies a file into the guest.
func (vm *VM) Put(path string, data []byte, mode uint32) error {
	_, err := vm.call(Request{Op: "put", Path: path, Data: data, Mode: mode}, time.Minute)
	return err
}

// Start runs a program in the guest under a node's name, its bridge carried
// to bridge on this computer, and returns the channel its exit arrives on.
func (vm *VM) Start(name, path string, args, env []string, dir, bridge string) (int, <-chan Reply, error) {
	ch := make(chan Reply, 1)
	vm.mu.Lock()
	vm.exits[name], vm.bridges[name] = ch, bridge
	vm.mu.Unlock()
	rep, err := vm.call(Request{Op: "start", Name: name, Path: path, Args: args, Env: env, Dir: dir}, 30*time.Second)
	if err != nil {
		vm.mu.Lock()
		delete(vm.exits, name)
		vm.mu.Unlock()
		return 0, nil, err
	}
	return rep.PID, ch, nil
}

// Stop ends a node's program.
func (vm *VM) Stop(name string) error {
	_, err := vm.call(Request{Op: "stop", Name: name}, 10*time.Second)
	return err
}

func freePort(ctx context.Context) (int, error) {
	l, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	a, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		return 0, errors.New("a TCP listener with no TCP address")
	}
	return a.Port, nil
}

// tail keeps the end of QEMU's stderr, for a VM that would not start.
type tail struct {
	mu sync.Mutex
	b  []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if n := len(t.b) - 2048; n > 0 {
		t.b = t.b[n:]
	}
	return len(p), nil
}

func (t *tail) said() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.b) == 0 {
		return ""
	}
	return ": " + string(t.b)
}

var _ io.Writer = (*tail)(nil)
