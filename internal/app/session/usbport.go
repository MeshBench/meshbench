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
	"github.com/MeshBench/meshbench/internal/firmware"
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

// attach is how one served device is plugged in on this computer.
type attach struct {
	run   func() ([]byte, error) // plugs it in, asking for a password
	shown string                 // the same thing to run by hand, where there is one
}

// attachHere is how this computer plugs a device in, as the administrator that
// needs, or why it cannot.
func attachHere(server, busid string) (attach, error) {
	args := []string{"attach", "-r", "127.0.0.1", "-b", busid}
	if i := strings.LastIndex(server, ":"); i >= 0 && server[i+1:] != "3240" {
		args = append([]string{"--tcp-port", server[i+1:]}, args...)
	}
	usbipCmd := "usbip " + strings.Join(args, " ")
	_, noTool := exec.LookPath("usbip")
	switch runtime.GOOS {
	case "linux":
		if _, err := exec.LookPath("pkexec"); err != nil {
			return attach{}, fmt.Errorf("plugging in needs the system's password prompt (pkexec), which this computer does not have")
		}
		a := attach{run: func() ([]byte, error) { return attachLinux(server, busid, "pkexec") }}
		if noTool == nil {
			a.shown = "sudo sh -c 'modprobe vhci-hcd && " + usbipCmd + "'"
		}
		return a, nil
	case "windows":
		if noTool != nil {
			return attach{}, fmt.Errorf("Windows needs a USB/IP driver to see a node as a USB device, and this computer has none: usbip-win2 is the signed one") //nolint:staticcheck // the system's name starts the sentence
		}
		cmd := "Start-Process usbip -Verb RunAs -WindowStyle Hidden -Wait -ArgumentList '" + strings.Join(args, " ") + "'"
		return attach{shown: usbipCmd, run: func() ([]byte, error) {
			return firmware.HideConsole(exec.Command("powershell", "-NoProfile", "-Command", cmd)).CombinedOutput() //nolint:gosec,noctx // usbip by name, with the port this session served; it waits for the person at the prompt
		}}, nil
	}
	return attach{}, fmt.Errorf("a Mac has no way to see a node as a USB device")
}

// attachLinux imports the device itself and has an administrator's shell hand
// the connection to the kernel. as is the command that asks for the password.
func attachLinux(server, busid string, as ...string) ([]byte, error) {
	c, devid, speed, err := usbip.Import(context.Background(), server, busid)
	if err != nil {
		return nil, err
	}
	defer func() { _ = c.Close() }()
	f, err := c.File()
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	argv := append(as, "sh", "-c", usbip.AttachScript(devid, speed))
	cmd := firmware.HideConsole(exec.Command(argv[0], argv[1:]...)) //nolint:gosec,noctx // pkexec by name, and a script of our own; it waits for the person at the prompt
	cmd.Stdin = f
	return cmd.CombinedOutput()
}

// usbTarget is a node the session offers as a USB device, by name.
func (s *Sim) usbTarget(name string) (addr string, attached func() bool, ok bool) {
	if l, ok := s.servedLink(name); ok && l.Kind == "usb" {
		return l.Addr, l.Attached, true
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
		if a, err := attachHere(server, busid); err != nil {
			out["cannot"] = err.Error()
		} else if a.shown != "" {
			out["command"] = a.shown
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
		how, err := attachHere(usbAddr(addr))
		if err != nil {
			return nil, err
		}
		h := s.usb()
		h.mu.Lock()
		h.plugging[name], h.failed[name] = true, ""
		h.mu.Unlock()
		go func() {
			out, err := how.run()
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
