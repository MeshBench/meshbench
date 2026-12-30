// Wiring a board's declared parts into whichever machine is running it.
//
// One function for both emulators, deliberately. What a board carries is a fact
// about the board, and the interface draws it from the same declaration, so a
// part that reached the guest under QEMU and quietly did not under Renode is a
// window telling the truth about one machine and not the other. It was, until
// the Renode path was made to come through here.
package engine

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
	"github.com/MeshBench/meshbench/internal/firmware/emulated/peripheral"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// withParts hangs everything the board declares off the node, and hands it back.
func withParts(node *emulated.EmulatedNode, board hw.Board, spec scenario.Node,
	set firmware.BuildSettings) (*emulated.EmulatedNode, error) {

	// The board's buttons, from the same declaration everything else comes
	// from. Only the ones it actually has: a board that declares none, or
	// declares one as absent, gets no channel rather than a channel nothing
	// can move.
	if p := board.Hardware; p != nil {
		var pins []int
		for _, part := range p.PartsOfKind(hw.Button) {
			if part.Pin != hw.PinNone {
				pins = append(pins, part.Pin)
			}
		}
		// A trackball's directions are buttons as far as the machine is
		// concerned - four lines the guest reads, moved from outside. It is
		// the firmware that decides an edge on one of them means a step.
		for _, part := range p.PartsOfKind(hw.Ball) {
			for _, pin := range part.Pins {
				if pin != hw.PinNone {
					pins = append(pins, pin)
				}
			}
		}
		// An e-paper panel's busy line is moved the same way, by the panel
		// rather than by a hand.
		if q := board.QEMU; q != nil && q.PanelBusy != 0 {
			pins, node.PanelBusy = append(pins, q.PanelBusy), q.PanelBusy
		}
		// A keyboard, a touch panel and the cell's own divider travel the same
		// channel, so the channel exists if the board has any of them.
		var kbd, touch uint8
		for _, part := range p.PartsOfKind(hw.Keys) {
			kbd = part.Addr
		}
		for _, part := range p.PartsOfKind(hw.Touch) {
			touch = part.Addr
		}
		meter, hasMeter := batteryMeter(board, spec.CellV)
		// Lamps are watched where the machine can follow an output, which is
		// Renode; QEMU's half needs a device in its fork (#600).
		var lamps []int
		if board.Renode != nil {
			for _, part := range p.PartsOfKind(hw.Lamp) {
				if part.Pin != hw.PinNone {
					lamps = append(lamps, part.Pin)
				}
			}
		}
		if len(pins) > 0 || kbd != 0 || touch != 0 || hasMeter || len(lamps) > 0 {
			// Renode cannot dial a socket file, so its boards get the same
			// channel on a loopback port. Which one a board uses is decided
			// here and nowhere else: everything above and below this line is
			// the same for both machines.
			bs, err := listenInputs(board, filepath.Join(node.Dir, "buttons.sock"))
			if err != nil {
				return nil, fmt.Errorf("engine: listening for %s's inputs: %w", spec.Name, err)
			}
			node.Buttons = bs
			node.ButtonPath = bs.Path()
			node.ButtonPort = bs.Port()
			node.ButtonPins = pins
			node.LampPins = lamps
			if board.Renode != nil {
				bs.PresetUSBPower(!spec.NoUSBCable)
			}
			node.KbdAddr, node.TouchAddr = kbd, touch
			if hasMeter {
				node.BatChannel, node.BatRaw, node.HasMeter = meter.channel, meter.raw, true
				// Held for the emulator to collect when it connects. QEMU is
				// also told at machine creation and hears it twice, which
				// costs nothing; Renode has no other way to be told at all.
				bs.Preset(meter.channel, meter.raw)
			}
		}
	}

	// The board's Bluetooth: the workbench connects to it the way a phone
	// would. An nRF52's radio is modelled on the air, and every nRF52 build
	// has one to advertise on - a repeater does once it is told to start an
	// update over the air. An ESP32's controller is played at HCI, which only
	// a build that links Espressif's Bluetooth calls into. What a build is
	// called does not say: ZephCore publishes one companion with Bluetooth
	// and USB in it. So every ESP32 is offered one, and its image decides.
	_, transport := spec.Firmware.Companion()
	if board.Renode != nil {
		air, err := bluetooth.Listen()
		if err != nil {
			return nil, fmt.Errorf("engine: listening for %s's Bluetooth: %w", spec.Name, err)
		}
		node.Air, node.AirPort = air, air.Port()
	} else {
		hci, err := bluetooth.ListenHCI(filepath.Join(node.Dir, "hci.sock"), bluetoothAddress(spec.Name))
		if err != nil {
			return nil, fmt.Errorf("engine: listening for %s's Bluetooth: %w", spec.Name, err)
		}
		node.HCI, node.NeedsBluetooth = hci, transport == "ble"
	}

	// The board's Wi-Fi, on every ESP32: the emulator decides whether it has
	// a model of this one's MAC, and leaves it unreached where it has not.
	if board.Renode == nil {
		w, err := emulated.NewWiFi(spec.WiFiAccess, node.Dir)
		if err != nil {
			return nil, fmt.Errorf("engine: %s's Wi-Fi: %w", spec.Name, err)
		}
		node.WiFi = w
	}

	// The card slot, where the board has one and the node has a card in it.
	//
	// A slot is not a fitted card: the board can only say the slot exists, and
	// whether this particular node has storage is the scenario's business -
	// except where the firmware insists, which it can, because a build that
	// keeps its settings on a card boots into nothing without one.
	if p := board.Hardware; p != nil {
		for _, part := range p.PartsOfKind(hw.Card) {
			if part.Pin == hw.PinNone {
				continue
			}
			if !spec.HasCard(true, set.CardRequired) {
				break
			}
			// The node's own, beside its sockets and its logs, unless it was
			// handed one somewhere else - which is how a card is shared
			// between nodes or prepared in advance.
			card := spec.CardFile
			if card == "" {
				card = filepath.Join(node.Dir, "card.img")
			}
			if err := os.MkdirAll(filepath.Dir(card), 0o755); err != nil {
				return nil, fmt.Errorf("engine: %s's card: %w", spec.Name, err)
			}
			if err := emulated.MakeCard(card); err != nil {
				return nil, fmt.Errorf("engine: %s's card: %w", spec.Name, err)
			}
			node.CardPath, node.CardCS = card, part.Pin
			break
		}
	}

	// The receiver, where the board has one. Fed from the node's own position
	// rather than from a log, so there is one place the node is and both the
	// channel and the handheld read it.
	if p := board.Hardware; p != nil && len(p.PartsOfKind(hw.GPS)) > 0 {
		g, err := peripheral.ListenGPS(filepath.Join(node.Dir, "gps.sock"),
			spec.Position.Lat, spec.Position.Lon, spec.HeightAGLm, gpsEpoch)
		if err != nil {
			return nil, fmt.Errorf("engine: listening for %s's receiver: %w", spec.Name, err)
		}
		node.GPS = g
		node.GPSPath = g.Path()
	}

	// The display, from the same declaration the machine's wiring comes from.
	// Only where something inside the machine will connect to the other end:
	// a listener nobody dials is a panel that waits for ever, and the window
	// above it would report a board that had drawn nothing as one that chose
	// not to.
	if p := board.Hardware; ScreenModelled(board) {
		ln, err := listenFrames(board, filepath.Join(node.Dir, "panel.sock"))
		if err != nil {
			return nil, fmt.Errorf("engine: listening for %s's display: %w", spec.Name, err)
		}
		node.Panel = ln
		node.PanelPath = ln.Path()
		node.PanelPort = ln.Port()
		node.PanelAddr = p.Screen.Addr
		// An SH1106 is an SSD1306 whose columns start two to the right. Not a
		// detail: the whole picture slides sideways without it, which reads as
		// a driver fault rather than a wrong constant.
		if p.Screen.Controller == "SH1106" {
			node.PanelOffset = 2
		}
		// A colour panel goes on the radio's controller instead, and needs
		// its own select and the command/data line to be told apart from it.
		if p.Screen.Bus == hw.BusSPI {
			node.PanelCS, node.PanelDC = p.Screen.CS, p.Screen.DC
			node.PanelWidth, node.PanelHgt = p.Screen.WidthPx, p.Screen.HeightPx
		}
		// Renode's I2C display model is told its glass too; QEMU's takes it
		// from the controller it emulates.
		if p.Screen.Bus == hw.BusI2C && board.Renode != nil {
			node.PanelWidth, node.PanelHgt = p.Screen.WidthPx, p.Screen.HeightPx
		}
	}
	return node, nil
}

// LampsWatched reports whether the machine that would run this board reports
// its lamps' levels: Renode does, by following each lamp's output; QEMU does
// not yet. Beside ScreenModelled for the same reason: the board view's
// Observed column is the one a person trusts.
func LampsWatched(board hw.Board) bool { return board.Renode != nil }

// ScreenModelled reports whether the machine that would run this board has a
// display model to put behind its declared screen.
//
// Beside the wiring rather than in the interface, and for the reason the meter
// learned: the window's Observed column is the one a person trusts, and a copy
// of this rule kept somewhere else went wrong within a day. A board whose panel
// nothing draws must read as "no display modelled" and never as "silent", which
// says the firmware chose not to draw.
//
// QEMU has both buses. So does Renode: the SPI panels - an ST7789 and an
// ST7735, sharing the radio's controller and told apart by chip select, which
// is how they are wired in copper - and an SSD1306 on I2C, registered on the
// TWIM at its address.
func ScreenModelled(board hw.Board) bool {
	p := board.Hardware
	if p == nil || p.Screen == nil {
		return false
	}
	if board.Renode != nil {
		// The generated platform description connects the display's select and
		// command lines by naming one port, so a board whose panel sat on the
		// other port would be wired wrong rather than unsupported. Both boards
		// that carry one have it on the radio's port; this is the check that
		// says so rather than a comment claiming it.
		// An I2C display hangs off the first TWIM at its address, where
		// MeshBenchOled answers for an SSD1306 or an SH1106 (#602).
		if p.Screen.Bus == hw.BusI2C {
			return p.Screen.Controller == "SSD1306" || p.Screen.Controller == "SH1106"
		}
		return p.Screen.Bus == hw.BusSPI &&
			p.Screen.CS != 0 && p.Screen.DC != 0 &&
			onSamePort(p.Screen.CS, board.Renode.NssPort) &&
			onSamePort(p.Screen.DC, board.Renode.NssPort)
	}
	return p.Screen.Bus == hw.BusI2C || p.Screen.Bus == hw.BusSPI
}

// onSamePort reports whether a flat pin is on the port Renode calls name.
// P0.x is x and P1.x is 32+x, the numbering every profile here uses.
func onSamePort(pin int, name string) bool {
	if name == "gpio1" {
		return pin >= 32
	}
	return pin < 32
}

// bluetoothAddress is a board's public Bluetooth address, the same each run
// for one node so a phone that paired with it knows it again. Under
// Espressif's own OUI, as the chip's would be.
func bluetoothAddress(name string) [6]byte {
	h := sha256.Sum256([]byte(name))
	// Least significant byte first, as HCI carries it.
	return [6]byte{h[0], h[1], h[2], 0x5d, 0x8b, 0x24}
}
