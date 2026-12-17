// A board out of the box, for a flasher: an ESP32-S3 powered up empty in its
// bootloader and offered as a USB device, so a web flasher writes MeshCore
// onto it as it would onto real hardware, and what it wrote comes back into
// the firmware library.
package session

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/mesh/companion/usbip"
)

type blankBoard struct {
	name, board, dir, addr, id string
	srv                        *usbip.Server
	dl                         *emulated.Download
	cancel                     context.CancelFunc
}

// espressifVID and usbJTAGSerialPID are what an ESP32-S3's own USB port
// enumerates as. A flasher reads them to choose how to reset the chip into
// its bootloader, so a blank board offered under any other id is reset as
// the wrong kind of board.
const espressifVID, usbJTAGSerialPID = 0x303A, 0x1001

// appOffset is where an ESP32 application sits after its bootloader and
// partition table.
const appOffset = 0x10000

// blankRole is what was flashed, read from the image itself: a companion
// keeps contacts and, over Bluetooth, a BLE name; anything else MeshCore
// publishes for these boards is taken as a repeater, and the person flashing
// it can say otherwise.
func blankRole(img []byte) string {
	switch {
	case bytes.Contains(img, []byte("get ble.name")):
		return "companion_radio_ble"
	case bytes.Contains(img, []byte("/contacts3")):
		return "companion_radio_usb"
	}
	return "simple_repeater"
}

// written is the flash up to its last byte that is not erased, rounded to a
// sector: a merged image as the flasher wrote it, without megabytes of 0xFF.
func written(flash []byte) []byte {
	end := len(bytes.TrimRight(flash, "\xff"))
	if end == 0 {
		return nil
	}
	if r := end % 4096; r != 0 {
		end += 4096 - r
	}
	return flash[:min(end, len(flash))]
}

// machineOf is the emulator machine a board runs under, or none.
func machineOf(b hw.Board) string {
	if b.QEMU == nil {
		return ""
	}
	return b.QEMU.Machine
}

// canBlank says whether a board can be offered blank: an ESP32-S3 whose USB
// socket is the chip's own port. On a board with a USB-to-serial bridge -
// the Heltec V3's CP2102 - the socket is the bridge's, under the bridge's
// ids, with the ROM on a UART behind it that the emulator cannot reach the
// same way, so offering it as the chip's own port would be a different board.
func canBlank(b hw.Board) error {
	if err := emulated.CanDownload(machineOf(b)); err != nil {
		return err
	}
	if !b.QEMU.ConsoleOnUSB {
		return fmt.Errorf("%s's USB socket is a USB-to-serial bridge, not the chip's own port, and only boards flashed over the chip's own USB can be powered up blank here", b.Name)
	}
	return nil
}

// resetLines is the ESP32-S3's USB Serial/JTAG reset logic, as a flasher
// drives it: RTS high with DTR low holds the chip in reset, DTR high with
// RTS low asks for the bootloader, and the chip starts again when the reset
// is let go - into the bootloader if it was asked for, from flash if not.
type resetLines struct {
	mu       sync.Mutex
	held, dl bool
	restart  func(download bool)
}

func (r *resetLines) set(dtr, rts bool) {
	r.mu.Lock()
	if dtr && !rts {
		r.dl = true
	}
	hold := rts && !dtr
	release := r.held && !hold
	r.held = hold
	dl := r.dl
	if release {
		r.dl = false
	}
	r.mu.Unlock()
	if release {
		go r.restart(dl)
	}
}

func registerUSBBlankVerbs(st *state.Store, s *Sim) {
	st.Handle("usb.blank.boards", func(_ *state.World, _ any) (any, error) {
		var out []string
		for _, b := range hw.Boards() {
			if canBlank(b) == nil {
				out = append(out, b.Name)
			}
		}
		return map[string]any{"boards": out}, nil
	})
	st.Handle("usb.blank", func(w *state.World, p any) (any, error) {
		name, _ := stringField(p, "board")
		b, err := hw.BoardByName(name)
		if err != nil {
			return nil, err
		}
		if err := canBlank(b); err != nil {
			return nil, err
		}
		h := s.usb()
		h.mu.Lock()
		busy := h.blank
		h.mu.Unlock()
		if busy != nil {
			return nil, fmt.Errorf("a blank %s is already powered up: keep or discard what was flashed onto it first", busy.board)
		}
		srv, err := h.server()
		if err != nil {
			return nil, err
		}
		dir, err := os.MkdirTemp("", "meshbench-blank-")
		if err != nil {
			return nil, err
		}
		label := "Blank " + b.Name
		dev := &usbip.Device{VID: espressifVID, PID: usbJTAGSerialPID, Maker: "MeshBench",
			Product: "MeshBench " + label, Serial: "BLANK-" + strings.ToUpper(b.Name)}
		ctx, cancel := context.WithCancel(context.Background())
		dl, err := emulated.StartDownload(ctx, machineOf(b), dir, dev)
		if err != nil {
			cancel()
			_ = os.RemoveAll(dir)
			return nil, err
		}
		dev.ToNode = dl.Write
		lines := &resetLines{restart: func(download bool) { _ = dl.Reset(download) }}
		dev.Lines = lines.set
		id := srv.Add(dev)
		bb := &blankBoard{name: label, board: b.Name, dir: dir, srv: srv, id: id, dl: dl, cancel: cancel,
			addr: "usbip://" + srv.Addr() + "/" + id}
		h.mu.Lock()
		h.blank = bb
		h.mu.Unlock()
		w.Say(label + " is powered up in its bootloader, waiting for a flasher")
		return map[string]any{"name": label, "board": b.Name}, nil
	})
	st.Handle("usb.blank.state", func(_ *state.World, _ any) (any, error) {
		h := s.usb()
		h.mu.Lock()
		b := h.blank
		h.mu.Unlock()
		if b == nil {
			return map[string]any{"powered": false}, nil
		}
		return map[string]any{"powered": true, "name": b.name, "board": b.board, "booted": b.dl.Booted() > 0}, nil
	})
	st.Handle("usb.blank.finish", func(w *state.World, p any) (any, error) {
		role, _ := stringField(p, "role")
		version, _ := namedField(p, "version")
		h := s.usb()
		h.mu.Lock()
		b := h.blank
		h.blank = nil
		h.mu.Unlock()
		if b == nil {
			return nil, fmt.Errorf("no blank board is powered up")
		}
		b.srv.Remove(b.id)
		b.dl.Stop()
		b.cancel()
		defer os.RemoveAll(b.dir)
		flash, err := os.ReadFile(b.dl.Flash)
		if err != nil {
			return nil, err
		}
		img := written(flash)
		// What a flasher writes without its erase box ticked is only the
		// application, at 0x10000: an update for a board that already has a
		// bootloader. A blank one has none, and would not start.
		if len(flash) > appOffset && flash[appOffset] == 0xE9 && (len(img) == 0 || img[0] != 0xE9) {
			w.Say(b.name + " is powered off; only the application was written, with no bootloader, so the board would not start")
			return map[string]any{"kept": false, "why": "only the application was written, at 0x10000, with no bootloader before it: a blank board needs the whole image, so tick Erase device in the flasher (it then writes the merged image from 0x0) and flash it again"}, nil
		}
		if len(img) == 0 || img[0] != 0xE9 {
			w.Say(b.name + " is powered off; nothing was flashed onto it")
			return map[string]any{"kept": false}, nil
		}
		if role == "" {
			role = blankRole(img)
		}
		if version == "" {
			version = "flashed-" + time.Now().Format("20060102-1504")
		}
		path := filepath.Join(b.dir, "flashed.bin")
		if err := os.WriteFile(path, img, 0o644); err != nil {
			return nil, err
		}
		cat := &firmware.Catalogue{CacheDir: firmware.DefaultCacheDir()}
		if _, err := cat.Import(path, b.board, role, version); err != nil {
			return nil, err
		}
		go func() { _, _ = st.Do(context.Background(), "firmware.rescan", nil) }()
		w.Say(fmt.Sprintf("what was flashed onto %s is in the library as %s %s for %s", b.name, role, version, b.board))
		return map[string]any{"kept": true, "board": b.board, "role": role, "version": version, "bytes": len(img)}, nil
	})
}
