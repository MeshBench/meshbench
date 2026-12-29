package emulated

import (
	"github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
	"github.com/MeshBench/meshbench/internal/firmware/emulated/peripheral"
	"time"
)

// What somebody can see on an emulated board, and what they can do to it.
//
// Kept beside the node rather than inside it because they are one shape of
// thing: every one of these is the far end of a socket the machine was given
// at bring-up, and none of them exists on a board whose profile does not
// declare the part.

// Screen is the last picture this board's display sent, and whether there is
// one at all.
//
// The last return says which: a board that declares no display and a board
// whose display has drawn nothing are different facts, and drawing an empty
// picture for both would report the first as the second.
func (e *EmulatedNode) Screen() (width, height, bpp int, on bool, bits []byte, have bool) {
	if e.Panel == nil {
		return 0, 0, 0, false, nil, false
	}
	f, _ := e.Panel.Frame()
	if f == nil {
		return 0, 0, 0, false, nil, false
	}
	return f.Width, f.Height, f.BPP, f.On, f.Bits, true
}

// ScreenSeq changes when this board draws and not otherwise.
//
// Its own method rather than a seventh return on Screen, which six callers
// would have had to be changed for and three of them are tests that do not
// care. What wants it is the interface: a panel that repaints every pixel of
// every frame costs a T-Deck seventy-six thousand fill operations a frame, and
// this is the number that says when it need not.
func (e *EmulatedNode) ScreenSeq() uint64 {
	if e.Panel == nil {
		return 0
	}
	_, seq := e.Panel.Frame()
	return seq
}

// panelEveryMs is how often an e-paper panel finishes what it was doing.
const panelEveryMs = 500

// Advanced is called with the run's clock each time the board is given time.
//
// An e-paper driver sends its panel something and waits, without a limit, for
// the busy line to say it is done. Some controllers say busy with the line
// high and some with it low, and the firmware tells which it has by looking.
// With no panel modelled, a line held either way is one that never finishes,
// and the board sat in its display's start-up for good. So the line goes low
// and comes back twice a second, which ends a wait of either kind, across the
// board's own restarts as well.
func (e *EmulatedNode) Advanced(ms uint32) {
	if e.PanelBusy == 0 || e.Buttons == nil || ms-e.panelAt < panelEveryMs {
		return
	}
	e.panelAt = ms
	// The machine holds a press for a moment of the board's own time before it
	// lets go, so the two together are a pulse the firmware can see.
	if e.Buttons.Press(e.PanelBusy, true) == nil {
		_ = e.Buttons.Press(e.PanelBusy, false)
	}
}

// PressButton holds one of this board's buttons down or lets it go.
func (e *EmulatedNode) PressButton(pin int, down bool) error {
	if e.Buttons == nil {
		return peripheral.ErrNoButtons()
	}
	return e.Buttons.Press(pin, down)
}

// ButtonHeld reports whether a pin is being held.
func (e *EmulatedNode) ButtonHeld(pin int) bool {
	return e.Buttons != nil && e.Buttons.Held(pin)
}

// SetReceiverTime sets the date and time this board's satellite receiver
// reports. Nothing where it has none.
func (e *EmulatedNode) SetReceiverTime(at time.Time) {
	if g := e.GPS; g != nil {
		g.SetTime(at)
	}
}

// TypeKey types one character at this board's keyboard.
func (e *EmulatedNode) TypeKey(ch byte) error {
	if e.Buttons == nil {
		return peripheral.ErrNoButtons()
	}
	return e.Buttons.Key(ch)
}

// TouchScreen reports where this board's panel is being touched.
func (e *EmulatedNode) TouchScreen(x, y int, down bool) error {
	if e.Buttons == nil {
		return peripheral.ErrNoButtons()
	}
	return e.Buttons.Touch(x, y, down)
}

// TouchUSB passes a flasher's 1200-baud touch to the board's own USB port.
func (e *EmulatedNode) TouchUSB() error {
	if e.Buttons == nil || !e.ConsoleOnUSB {
		return peripheral.ErrNoButtons()
	}
	return e.Buttons.TouchUSB()
}

// SetMeter is what the board's converter reads on a channel from now on.
//
// The number rather than a voltage, because the scale between them is the
// board's divider and belongs with the board. Sent down the same channel the
// buttons use: the cell is an input to the firmware like any other, and one
// channel per board is what keeps it that way.
func (e *EmulatedNode) SetMeter(channel int, raw uint16) error {
	if e.Buttons == nil {
		return peripheral.ErrNoButtons()
	}
	if e.BatRaw == raw {
		return nil
	}
	e.BatRaw = raw
	return e.Buttons.Analog(channel, raw)
}

// SetUSBPower puts a USB cable in the board, or pulls it out. Only an nRF52
// under Renode notices.
func (e *EmulatedNode) SetUSBPower(on bool) error {
	if e.Emulator != Renode {
		return nil
	}
	if e.Buttons == nil {
		return peripheral.ErrNoButtons()
	}
	return e.Buttons.USBPower(on)
}

// PowerOn starts the board as from no power at all, without starting its
// emulator again. Only an nRF52 under Renode can.
func (e *EmulatedNode) PowerOn() error {
	if e.Emulator != Renode {
		return nil
	}
	if e.Buttons == nil {
		return peripheral.ErrNoButtons()
	}
	return e.Buttons.PowerOn()
}

// SwitchedOff reports whether the firmware has switched the chip off.
func (e *EmulatedNode) SwitchedOff() bool {
	return e.Buttons != nil && e.Buttons.Off()
}

// Lamps is each watched lamp pin's level and how many times it changed, or
// false where nothing watches this board's lamps.
func (e *EmulatedNode) Lamps() (lit map[int]bool, changes map[int]int, watched bool) {
	if e.Buttons == nil || len(e.LampPins) == 0 {
		return nil, nil, false
	}
	lit, changes = e.Buttons.Lamps()
	if lit == nil {
		lit, changes = map[int]bool{}, map[int]int{}
	}
	return lit, changes, true
}

// BluetoothRadio is the board's Bluetooth, for the workbench to connect to
// as a phone would; nil where the board's build has none. An nRF52's is its
// radio on the air, an ESP32's its controller at HCI.
func (e *EmulatedNode) BluetoothRadio() bluetooth.Radio {
	e.mu.Lock()
	defer e.mu.Unlock()
	switch {
	case e.Air != nil:
		return e.Air
	case e.HCI != nil:
		return e.HCI
	}
	return nil
}

// BootedThroughBootloader says whether the board boots through its own
// bootloader, which is what takes an update over Bluetooth: the maker's, or
// one an update left on the board.
func (e *EmulatedNode) BootedThroughBootloader() bool {
	if e.Emulator != Renode {
		return false
	}
	if e.BoardBootloader != "" {
		return true
	}
	base, _ := UF2Base(e.Image)
	flash := e.boardFlash()
	return flash != nil && boardFits(flash, base)
}
