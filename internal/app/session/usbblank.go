// A board out of the box, for a flasher: an ESP32 board on the mesh with its
// flash erased, held in its bootloader and plugged in over USB as the USB
// serial chip that board carries, so a web flasher writes MeshCore onto it as
// it would onto real hardware. The flasher's reset starts what it wrote, with
// the board's radio on the mesh, and keeping it puts it in the library.
package session

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/app/resource"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/mesh/companion/usbip"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// blankBoard is the board that was powered up blank, by node and hardware.
type blankBoard struct{ name, board string }

// appOffset is where an ESP32 application sits after its bootloader and
// partition table.
const appOffset = 0x10000

// blankUSB is the USB device a board presents: the bridge chip it carries,
// or the chip's own USB Serial/JTAG. The ids are the real chips', because a
// flasher and a driver both choose what to do by them.
func blankUSB(b hw.Board, name string) *usbip.Device {
	d := &usbip.Device{Maker: "MeshBench", Product: "MeshBench " + name,
		Serial: "BLANK-" + strings.ToUpper(strings.Map(func(r rune) rune {
			if r == ' ' {
				return '_'
			}
			return r
		}, b.Name))}
	_, vid, pid, _ := usbIdentity(b)
	d.VID, d.PID = vid, pid
	if b.QEMU != nil {
		d.Chip = map[string]string{"CP2102": usbip.CP210x, "CH9102": usbip.CH9102}[b.QEMU.USBBridge]
	}
	return d
}

// canBlank says whether a board can be powered up blank here: an ESP32
// whose USB serial chip is known - the S3's own port, or a recorded bridge -
// or an nRF52 whose bootloader MeshBench fetches and whose USB ids are
// recorded.
func canBlank(b hw.Board) error {
	switch {
	case b.Renode != nil:
		if !resource.KnowsBootloader(b.Name) {
			return fmt.Errorf("%s has no bootloader MeshBench can fetch yet, and a blank nRF52 board is only its bootloader", b.Name)
		}
	case b.QEMU == nil:
		return fmt.Errorf("%s names no emulator, so it cannot be powered up blank", b.Name)
	default:
		if err := emulated.CanBlank(b.QEMU.Machine); err != nil {
			return err
		}
	}
	if _, _, _, ok := usbIdentity(b); !ok {
		return fmt.Errorf("which USB serial chip %s carries is not recorded in its profile yet, so it cannot be plugged in as that board", b.Name)
	}
	return nil
}

// resetLines is how DTR and RTS reach an ESP32's EN and GPIO0, as a flasher
// drives them. The S3's own USB Serial/JTAG decodes them so, and a bridge
// board's pair of transistors wires them so: RTS high with DTR low holds the
// chip in reset, and DTR high with RTS low holds GPIO0 low.
//
// The chip starts again once the reset is let go, but not at that instant:
// EN rises through an RC, and GPIO0 is read when it gets there. esptool's
// classic reset passes through both lines high on its way from holding the
// reset to holding GPIO0 - which lets EN go - and on a board the GPIO0 it
// reads is the one a few milliseconds later. So the chip is started after
// enSettle, into its bootloader if GPIO0 was held low by then. The S3's own
// USB Serial/JTAG also remembers being asked for the bootloader before the
// reset; a bridge's transistors remember nothing, so on a bridge board a
// line glitch while a port is being opened chooses nothing.
type resetLines struct {
	mu                 sync.Mutex
	dtr, rts, held, dl bool
	pending, bridge    bool
	restart            func(download bool)
	settle             time.Duration
}

// enSettle is how long EN takes to rise after the reset is let go.
const enSettle = 30 * time.Millisecond

func (r *resetLines) set(dtr, rts bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dtr, r.rts = dtr, rts
	if dtr && !rts && !r.bridge {
		r.dl = true
	}
	hold := rts && !dtr
	release := r.held && !hold
	r.held = hold
	if !release || r.pending {
		return
	}
	r.pending = true
	settle := r.settle
	if settle == 0 {
		settle = enSettle
	}
	time.AfterFunc(settle, func() {
		r.mu.Lock()
		r.pending = false
		if r.held {
			r.mu.Unlock()
			return
		}
		dl := r.dl || (r.dtr && !r.rts)
		r.dl = false
		r.mu.Unlock()
		r.restart(dl)
	})
}

// isBlankBoard says whether a node is the board powered up empty.
func (s *Sim) isBlankBoard(name string) bool {
	h := s.usb()
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.blank != nil && h.blank.name == name && s.hasNode(name)
}

// serveBlank puts the blank board on its USB cable: its chip's own ids, and
// control lines that reset it as a flasher expects.
func (s *Sim) serveBlank(st *state.Store, name string) error {
	h := s.usb()
	h.mu.Lock()
	board := h.blank.board
	h.mu.Unlock()
	b, err := hw.BoardByName(board)
	if err != nil {
		return err
	}
	srv, err := s.usb().server()
	if err != nil {
		return err
	}
	dev := blankUSB(b, name)
	restart := func(download bool) {
		_, _ = st.Do(context.Background(), "usb.blank.reset", map[string]any{"node": name, "download": download})
	}
	if b.QEMU != nil {
		dev.Lines = (&resetLines{bridge: b.QEMU.USBBridge != "", restart: restart}).set
	} else {
		t := &touch{send: func() { s.touchUSB(name, restart) }}
		dev.Lines, dev.Baud = t.lines, t.baud
	}
	link, err := s.eng.ServeUSB(name, srv, dev)
	if err != nil {
		return err
	}
	s.setServedLink(name, link, nil)
	return nil
}

func registerUSBBlankVerbs(st *state.Store, s *Sim) {
	st.Handle("usb.blank.boards", func(_ *state.World, _ any) (any, error) {
		var out []string
		for _, b := range hw.Boards() {
			if canBlank(b) == nil && s.mayEmulate(b) == nil {
				out = append(out, b.Name)
			}
		}
		return map[string]any{"boards": out}, nil
	})
	st.Handle("usb.blank", func(w *state.World, p any) (any, error) {
		bn, _ := stringField(p, "board")
		b, err := hw.BoardByName(bn)
		if err != nil {
			return nil, err
		}
		if err := canBlank(b); err != nil {
			return nil, err
		}
		if err := s.mayEmulate(b); err != nil {
			return nil, err
		}
		if s.eng == nil || len(s.nodes) == 0 {
			return nil, fmt.Errorf("open a mesh first: a blank board joins one, on its radio")
		}
		name := "Blank " + b.Name
		for i := 2; s.hasNode(name); i++ {
			name = fmt.Sprintf("Blank %s %d", b.Name, i)
		}
		at := s.nodes[0].Position
		if _, err := s.placeNode(st, w, map[string]any{"name": name,
			"lat": at.Lat + 0.002, "lon": at.Lon + 0.002, "board": b.Name}); err != nil {
			return nil, err
		}
		for i := range s.nodes {
			if s.nodes[i].Name == name {
				// What it runs is what gets flashed onto it, not its
				// neighbours' build, which placing it gave it.
				s.nodes[i].Firmware = scenario.FirmwareRef{Board: b.Name, Blank: true}
			}
		}
		w.Nodes = keepSelected(w.Nodes, stateNodes(s.nodes))
		// Out of the box: whatever a board of this name was flashed with
		// before is not on this one. A reset keeps it; a new board does not.
		forgetFlash(firmware.NodeWorkDir(name))
		s.eng.PinBlank(name, b.Name)
		s.eng.SetBootloader(name, true)
		if err := s.startNode(context.Background(), name, s.seed); err != nil {
			s.unplace(w, name)
			return nil, err
		}
		h := s.usb()
		h.mu.Lock()
		h.blank = &blankBoard{name: name, board: b.Name}
		h.mu.Unlock()
		if err := s.serveBlank(st, name); err != nil {
			return nil, err
		}
		w.Endpoints = s.endpoints()
		// A board on a cable is powered, and its chip runs on the mesh's
		// clock: paused, the bootloader would never answer the flasher.
		w.Playing = true
		w.Say(name + " is on the mesh with its flash erased, in its bootloader, waiting for a flasher")
		return map[string]any{"name": name, "board": b.Name}, nil
	})
	st.HandleInternal("usb.blank.reset", func(w *state.World, p any) (any, error) {
		name, _ := stringField(p, "node")
		download, _ := boolField(p, "download")
		if s.eng == nil {
			return nil, nil
		}
		s.eng.SetBootloader(name, download)
		_ = s.stopNode(name)
		if err := s.startNode(context.Background(), name, s.seed); err != nil {
			w.Say(name + " did not start again: " + err.Error())
			return nil, nil //nolint:nilerr // the failure is reported above; the callback itself did its job
		}
		if l, ok := s.servedLink(name); ok {
			l.Reattach()
		}
		if download {
			w.Say(name + " reset into its bootloader")
		} else {
			w.Say(name + " reset, and started from its flash")
		}
		return nil, nil
	})
	st.Handle("usb.blank.state", func(_ *state.World, _ any) (any, error) {
		h := s.usb()
		h.mu.Lock()
		b := h.blank
		h.mu.Unlock()
		if b == nil || !s.hasNode(b.name) {
			return map[string]any{"powered": false}, nil
		}
		booted := s.eng != nil && !s.eng.InBootloader(b.name)
		if bd, err := hw.BoardByName(b.board); err == nil && bd.Renode != nil {
			// Its bootloader starts what it wrote without a reset, so
			// whether it started is whether there is an application to.
			_, _, booted = emulated.KeptApplication(firmware.NodeWorkDir(b.name))
		}
		out := map[string]any{"powered": true, "name": b.name, "board": b.board, "booted": booted}
		if bd, err := hw.BoardByName(b.board); err == nil {
			out["usb_chip"], _, _, _ = usbIdentity(bd)
			out["bridge"] = bd.QEMU != nil && bd.QEMU.USBBridge != ""
			out["nrf52"] = bd.Renode != nil
		}
		return out, nil
	})
	st.Handle("usb.blank.finish", func(w *state.World, p any) (any, error) {
		role, _ := stringField(p, "role")
		version, _ := namedField(p, "version")
		h := s.usb()
		h.mu.Lock()
		b := h.blank
		h.mu.Unlock()
		if b == nil {
			return nil, fmt.Errorf("no blank board is powered up")
		}
		dir := firmware.NodeWorkDir(b.name)
		read := flashedESP32
		if bd, err := hw.BoardByName(b.board); err == nil && bd.Renode != nil {
			read = flashedNRF52
		}
		f, why, err := read(dir)
		if err != nil || why != "" {
			return map[string]any{"kept": false, "why": why}, err
		}
		return keepFlashed(st, w, b, f, firmware.CanonicalRole(role), version)
	})
}

// mayEmulate refuses a board the engine would refuse to start, in its words,
// before anything is put on the mesh for it.
func (s *Sim) mayEmulate(b hw.Board) error {
	if s.unverifiedWiring || hw.EmulationSupported(b.Name) {
		return nil
	}
	return engine.UnwatchedWiring(b.Name)
}

// unplace takes a blank board that would not start back off the mesh, so a
// failed power-up leaves nothing behind.
func (s *Sim) unplace(w *state.World, name string) {
	var keep []scenario.Node
	for _, n := range s.nodes {
		if n.Name != name {
			keep = append(keep, n)
		}
	}
	s.buildSeeded(keep, s.freqMHz, s.seed)
	w.Nodes = keepSelected(w.Nodes, stateNodes(keep))
}
