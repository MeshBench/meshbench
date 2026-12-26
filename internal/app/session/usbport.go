// A served node as a USB device the operating system attaches: the USB/IP
// server it is offered on, the command that plugs it in on this computer, and
// the verbs that report and run it.
package session

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/mesh/companion/usbip"
	"github.com/MeshBench/meshbench/internal/sim/engine"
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
	blank *cabledBoard
	// boards is the others served over USB as the hardware they emulate.
	boards map[string]*cabledBoard
}

func (s *Sim) usb() *usbHub {
	return DomainState(s, "usb", func() *usbHub {
		return &usbHub{plugging: map[string]bool{}, failed: map[string]string{}, boards: map[string]*cabledBoard{}}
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
	asks  bool                   // whether the system asks for an administrator first
}

// errNoUSBDriver is Windows without the driver that would see a node. It is
// told apart from the rest because it is the one MeshBench can fetch.
var errNoUSBDriver = errors.New("Windows needs a USB driver before it can see a board, and this computer does not have it yet") //nolint:staticcheck // the system's name starts the sentence

// attachHere is how this computer plugs a device in, or why it cannot. Linux
// needs an administrator for it; Windows' driver takes it from anybody.
func attachHere(server, busid string) (attach, error) {
	args := []string{"attach", "-r", "127.0.0.1", "-b", busid}
	if i := strings.LastIndex(server, ":"); i >= 0 && server[i+1:] != "3240" {
		args = append([]string{"--tcp-port", server[i+1:]}, args...)
	}
	usbipCmd := "usbip " + strings.Join(args, " ")
	tool, haveTool := usbip.Tool()
	switch runtime.GOOS {
	case "linux":
		if _, err := exec.LookPath("pkexec"); err != nil {
			return attach{}, fmt.Errorf("plugging in needs the system's password prompt (pkexec), which this computer does not have")
		}
		a := attach{asks: true, run: func() ([]byte, error) { return attachLinux(server, busid, "pkexec") }}
		if haveTool {
			a.shown = "sudo sh -c 'modprobe vhci-hcd && " + usbipCmd + "'"
		}
		return a, nil
	case "windows":
		if !haveTool {
			return attach{}, errNoUSBDriver
		}
		// Once: a device that has gone is reported, not waited for in the
		// driver long after the board was put away.
		args = append(args, "--once")
		return attach{shown: `& "` + tool + `" ` + strings.Join(args, " "), run: func() ([]byte, error) {
			return firmware.HideConsole(exec.Command(tool, args...)).CombinedOutput() //nolint:gosec,noctx // the driver's own command, with the port this session served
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
func (s *Sim) usbTarget(name string) (*engine.CompanionLink, bool) {
	l, ok := s.servedLink(name)
	return l, ok && l.Kind == "usb"
}

// cpDriver is where Silicon Labs keeps the CP2102's Windows driver. The other
// chips a board here presents use the serial driver Windows comes with.
const cpDriver = "https://www.silabs.com/developer-tools/usb-to-uart-bridge-vcp-drivers"

// hostSees says what the operating system made of an attached device: the
// port to pick, or what stands in the way of there being one.
func hostSees(d *usbip.Device) map[string]any {
	at := d.OnHost()
	switch {
	case at.Port != "":
		return map[string]any{"port": at.Port, "label": at.Label}
	case at.NoDriver && d.Chip == usbip.CP210x:
		return map[string]any{"waiting": "Windows has no driver for this board's USB chip, a CP2102, yet. Online, it may find one by itself within a few minutes. Otherwise install the one its maker offers, as for a real board", "driver_page": cpDriver}
	case at.NoDriver:
		return map[string]any{"waiting": "Windows is still setting this board up"}
	case at.Stopped:
		return map[string]any{"waiting": "Windows has a driver for this board and it has not started. If this stays, unplug the board and plug it in again"}
	}
	return map[string]any{}
}

func registerUSBVerbs(st *state.Store, s *Sim) {
	st.Handle("usb.state", func(_ *state.World, p any) (any, error) {
		name, _ := stringField(p, "node")
		l, ok := s.usbTarget(name)
		if !ok {
			return map[string]any{"node": name, "served": false, "unplugged": s.isBlankBoard(name)}, nil
		}
		server, busid := usbAddr(l.Addr)
		h := s.usb()
		h.mu.Lock()
		plugging, failed := h.plugging[name], h.failed[name]
		h.mu.Unlock()
		out := map[string]any{"node": name, "served": true, "server": server, "busid": busid,
			"attached": l.Attached(), "plugging": plugging, "failed": failed}
		if l.Attached() {
			maps.Copy(out, hostSees(l.USB()))
		}
		if a, err := attachHere(server, busid); err != nil {
			out["cannot"], out["needs_driver"] = err.Error(), errors.Is(err, errNoUSBDriver)
		} else {
			out["asks"] = a.asks
			if a.shown != "" {
				out["command"] = a.shown
			}
		}
		return out, nil
	})
	st.Handle("usb.plug", func(w *state.World, p any) (any, error) {
		name, _ := stringField(p, "node")
		l, ok := s.usbTarget(name)
		if !ok && s.isBlankBoard(name) {
			// Unplugged before: the board is still powered, so the cable
			// goes back in.
			if err := s.serveBlank(st, name); err != nil {
				return nil, err
			}
			w.Endpoints = s.endpoints()
			l, ok = s.usbTarget(name)
		}
		if !ok {
			return nil, fmt.Errorf("%s is not served over USB: serve it with bench.serve kind=usb first", name)
		}
		if l.Attached() {
			return nil, fmt.Errorf("%s is already plugged in", name)
		}
		how, err := attachHere(usbAddr(l.Addr))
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
		said := ": plugging in"
		if how.asks {
			said += "; the system asks for an administrator's password"
		}
		w.Say(name + said)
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
