package session

import (
	"context"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/mesh/companion/usbip"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// wireReset joins a USB device's control lines to the board behind it, so an
// editor or a flasher resets it into its bootloader and back as it would a
// real one.
func (s *Sim) wireReset(st *state.Store, dev *usbip.Device, name string, b hw.Board, on *cabledBoard) {
	restart := func(download bool) {
		_, _ = st.Do(context.Background(), "usb.blank.reset", map[string]any{"node": name, "download": download})
	}
	if b.QEMU != nil {
		dev.FromNode = on.loading.heard
		dev.Lines = (&resetLines{bridge: b.QEMU.USBBridge != "", restart: restart, mute: dev.Mute}).set
		return
	}
	t := &touch{send: func() { s.touchUSB(name, restart) }}
	dev.Lines, dev.Baud = t.lines, t.baud
}

// serveOnUSB offers a node as a USB serial device. An emulated board goes on
// the cable as itself: its own chip's ids, and lines that reset it, so firmware
// is uploaded over what it is running, from an editor, with nothing erased
// first. Anything else is a plain serial device.
func (s *Sim) serveOnUSB(st *state.Store, name string) (*engine.CompanionLink, error) {
	h := s.usb()
	srv, err := h.server()
	if err != nil {
		return nil, err
	}
	b, ok := s.flashableBoard(name)
	if !ok {
		return s.eng.ServeCompanionUSB(name, srv, pidCodesVID, pidCodesPID)
	}
	on := &cabledBoard{name: name, board: b.Name}
	h.mu.Lock()
	h.boards[name] = on
	h.mu.Unlock()
	dev := blankUSB(b, name)
	dev.Serial = strings.ReplaceAll(name, " ", "_")
	s.wireReset(st, dev, name, b, on)
	return s.eng.ServeUSB(name, srv, dev)
}

// usbPortOf is the serial port this computer gave a node plugged in over USB,
// or nothing.
func (s *Sim) usbPortOf(name string) string {
	l, ok := s.usbTarget(name)
	if !ok || !l.Attached() {
		return ""
	}
	return l.USB().OnHost().Port
}

// flashableBoard is the board a node emulates, when it can be flashed over its
// cable: its USB side is known and, for an nRF52, its bootloader is on this
// computer, because that is what takes the flash. One without is a plain port.
func (s *Sim) flashableBoard(name string) (hw.Board, bool) {
	for _, n := range s.nodes {
		if n.Name != name || n.Firmware.Board == "" {
			continue
		}
		b, err := hw.BoardByName(n.Firmware.Board)
		if err != nil || canBlank(b) != nil {
			return b, false
		}
		return b, b.QEMU != nil || emulated.BootloaderHex(b.Name) != ""
	}
	return hw.Board{}, false
}

// cabled is the board of this name on a USB cable, blank or not, or nil.
func (s *Sim) cabled(name string) *cabledBoard {
	h := s.usb()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.blank != nil && h.blank.name == name {
		return h.blank
	}
	return h.boards[name]
}
