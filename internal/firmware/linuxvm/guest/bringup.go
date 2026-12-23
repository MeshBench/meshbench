//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// bringUp is what an init system would do, and only that: the filesystems a
// program expects, and loopback up.
func bringUp() error {
	for _, m := range []struct{ src, dst, kind string }{
		{"proc", "/proc", "proc"}, {"sysfs", "/sys", "sysfs"},
		{"devtmpfs", "/dev", "devtmpfs"}, {"tmpfs", "/tmp", "tmpfs"}, {"tmpfs", "/n", "tmpfs"},
	} {
		_ = os.MkdirAll(m.dst, 0o755)
		if err := unix.Mount(m.src, m.dst, m.kind, 0, ""); err != nil && err != unix.EBUSY {
			return fmt.Errorf("mount %s: %w", m.dst, err)
		}
	}
	// Loopback only: the bridges reach the host over the agent's port, not a
	// network, so there is no network driver to load.
	return ifUp("lo", [4]byte{127, 0, 0, 1}, [4]byte{255, 0, 0, 0})
}

// openPort finds the virtio-serial port by the name the host gave it.
func openPort(name string) (*os.File, error) {
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ports, _ := filepath.Glob("/sys/class/virtio-ports/*/name")
		for _, p := range ports {
			if b, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(b)) == name {
				return os.OpenFile("/dev/"+filepath.Base(filepath.Dir(p)), os.O_RDWR, 0)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, fmt.Errorf("no virtio-serial port named %s", name)
}

type ifreqAddr struct {
	name [unix.IFNAMSIZ]byte
	addr unix.RawSockaddrInet4
	_    [8]byte
}

type ifreqFlags struct {
	name  [unix.IFNAMSIZ]byte
	flags uint16
	_     [22]byte
}

func ifUp(name string, ip, mask [4]byte) error {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM, 0)
	if err != nil {
		return err
	}
	defer func() { _ = unix.Close(fd) }()
	set := func(req uint, a [4]byte) error {
		var r ifreqAddr
		copy(r.name[:], name)
		r.addr.Family, r.addr.Addr = unix.AF_INET, a
		return ioctl(fd, req, unsafe.Pointer(&r)) //nolint:gosec // an ioctl takes its request by address
	}
	if err := set(unix.SIOCSIFADDR, ip); err != nil {
		return fmt.Errorf("%s address: %w", name, err)
	}
	if err := set(unix.SIOCSIFNETMASK, mask); err != nil {
		return fmt.Errorf("%s netmask: %w", name, err)
	}
	var f ifreqFlags
	copy(f.name[:], name)
	f.flags = unix.IFF_UP | unix.IFF_RUNNING
	if err := ioctl(fd, unix.SIOCSIFFLAGS, unsafe.Pointer(&f)); err != nil { //nolint:gosec // as above
		return fmt.Errorf("%s up: %w", name, err)
	}
	return nil
}

func ioctl(fd int, req uint, p unsafe.Pointer) error {
	_, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(req), uintptr(p))
	if e != 0 {
		return e
	}
	return nil
}
