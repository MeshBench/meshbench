// A served node as a USB device the operating system attaches: the USB/IP
// server it is offered on, the command that plugs it in on this computer, and
// the verbs that report and run it.
package session

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/companion/usbip"
)

// usbHub is the session's one USB/IP server, started the first time a node
// is served over USB and kept for the life of the session.
type usbHub struct {
	mu  sync.Mutex
	srv *usbip.Server
	// plugging is the nodes whose attach command is running, waiting on the
	// system's password prompt.
	plugging map[string]bool
	failed   map[string]string
	// blank is the board powered up empty for a flasher, if there is one:
	// one at a time, because it is an emulated board like any other.
	blank *blankBoard
}

func (s *Sim) usb() *usbHub {
	return DomainState(s, "usb", func() *usbHub {
		return &usbHub{plugging: map[string]bool{}, failed: map[string]string{}}
	})
}

// server is the hub's listener: the usual USB/IP port when it is free, so the
// attach command needs no port named, and any loopback port when it is not.
func (h *usbHub) server() (*usbip.Server, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.srv != nil {
		return h.srv, nil
	}
	srv, err := usbip.Listen("127.0.0.1:3240")
	if err != nil {
		if srv, err = usbip.Listen("127.0.0.1:0"); err != nil {
			return nil, err
		}
	}
	h.srv = srv
	return srv, nil
}

// pidCodesTest is pid.codes' test vendor and product: an id for a device that
// is not a product, which a simulated board is not.
const pidCodesVID, pidCodesPID = 0x1209, 0x0001

// usbAddr splits a served link's address into the server and the bus id.
func usbAddr(addr string) (server, busid string) {
	rest := strings.TrimPrefix(addr, "usbip://")
	i := strings.LastIndex(rest, "/")
	if i < 0 {
		return rest, ""
	}
	return rest[:i], rest[i+1:]
}

// attachCommand is what plugs a device in on this computer, run as the
// administrator it needs, or why this computer cannot.
func attachCommand(server, busid string) ([]string, error) {
	port := ""
	if i := strings.LastIndex(server, ":"); i >= 0 && server[i+1:] != "3240" {
		port = server[i+1:]
	}
	switch runtime.GOOS {
	case "linux":
		if _, err := exec.LookPath("usbip"); err != nil {
			return nil, fmt.Errorf("this computer has no usbip command: install your system's usbip package (usbip on Arch and Fedora, linux-tools-generic on Ubuntu)")
		}
		cmd := "modprobe vhci-hcd && usbip "
		if port != "" {
			cmd += "--tcp-port " + port + " "
		}
		return []string{"pkexec", "sh", "-c", cmd + "attach -r 127.0.0.1 -b " + busid}, nil
	case "windows":
		if _, err := exec.LookPath("usbip"); err != nil {
			return nil, fmt.Errorf("this computer has no usbip command: install usbip-win2, the signed USB/IP driver for Windows")
		}
		args := "attach -r 127.0.0.1 -b " + busid
		if port != "" {
			args = "--tcp-port " + port + " " + args
		}
		return []string{"powershell", "-NoProfile", "-Command",
			"Start-Process usbip -Verb RunAs -Wait -ArgumentList '" + args + "'"}, nil
	}
	return nil, fmt.Errorf("%s has no USB/IP client, so a node cannot be plugged in as a USB device here; serve it over TCP or as a virtual serial port instead", runtime.GOOS)
}

// usbTarget is a USB device the session offers by name: a node served over
// USB, or the blank board waiting for a flasher.
func (s *Sim) usbTarget(name string) (addr string, attached func() bool, ok bool) {
	if l, ok := s.servedLink(name); ok && l.Kind == "usb" {
		return l.Addr, l.Attached, true
	}
	h := s.usb()
	h.mu.Lock()
	b := h.blank
	h.mu.Unlock()
	if b != nil && b.name == name {
		return b.addr, func() bool { return b.srv.Attached(b.id) }, true
	}
	return "", nil, false
}

func registerUSBVerbs(st *state.Store, s *Sim) {
	st.Handle("usb.state", func(_ *state.World, p any) (any, error) {
		name, _ := stringField(p, "node")
		addr, attached, ok := s.usbTarget(name)
		if !ok {
			return map[string]any{"node": name, "served": false}, nil
		}
		server, busid := usbAddr(addr)
		h := s.usb()
		h.mu.Lock()
		plugging, failed := h.plugging[name], h.failed[name]
		h.mu.Unlock()
		out := map[string]any{"node": name, "served": true, "server": server, "busid": busid,
			"attached": attached(), "plugging": plugging, "failed": failed}
		if cmd, err := attachCommand(server, busid); err != nil {
			out["cannot"] = err.Error()
		} else {
			out["command"] = strings.Join(cmd, " ")
		}
		return out, nil
	})
	st.Handle("usb.plug", func(w *state.World, p any) (any, error) {
		name, _ := stringField(p, "node")
		addr, attached, ok := s.usbTarget(name)
		if !ok {
			return nil, fmt.Errorf("%s is not served over USB: serve it with bench.serve kind=usb first", name)
		}
		if attached() {
			return nil, fmt.Errorf("%s is already plugged in", name)
		}
		cmd, err := attachCommand(usbAddr(addr))
		if err != nil {
			return nil, err
		}
		h := s.usb()
		h.mu.Lock()
		h.plugging[name], h.failed[name] = true, ""
		h.mu.Unlock()
		go func() {
			out, err := exec.Command(cmd[0], cmd[1:]...).CombinedOutput()
			why := ""
			if err != nil {
				why = strings.TrimSpace(string(out))
				if why == "" {
					why = err.Error()
				}
			}
			_, _ = st.Do(context.Background(), "usb.plugged", map[string]any{"node": name, "failed": why})
		}()
		w.Say(name + ": plugging in; the system asks for an administrator's password")
		return map[string]any{"node": name, "plugging": true}, nil
	})
	st.HandleInternal("usb.plugged", func(w *state.World, p any) (any, error) {
		name, _ := stringField(p, "node")
		why, _ := namedField(p, "failed")
		h := s.usb()
		h.mu.Lock()
		delete(h.plugging, name)
		h.failed[name] = why
		h.mu.Unlock()
		if why != "" {
			w.Say(name + " was not plugged in: " + why)
		} else {
			w.Say(name + " is plugged in as a USB serial device")
		}
		w.Endpoints = s.endpoints()
		return nil, nil
	})
}
