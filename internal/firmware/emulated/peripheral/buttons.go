package peripheral

import (
	"context"
	"io"
	"net"
	"os"
	"sync"
)

// ButtonSender works a board's inputs: its buttons, its keyboard, its touch
// panel.
//
// The other half of the panel. A board's lamps are outputs to watch and these
// are inputs to drive, and the interface that draws one should be able to work
// the other.
//
// It listens and the emulator connects, as the display does, because the
// emulator is started by us and dies with us - the side that outlives the
// other should own the address. More than one device connects: the buttons,
// the keyboard and the touch panel are separate peripherals inside the
// machine, so every message goes to all of them and each keeps the ones
// tagged for it.
type ButtonSender struct {
	mu    sync.Mutex
	conns []net.Conn
	// held is what each pin was last driven to, so a caller can ask what is
	// pressed without the guest being the only record of it.
	held map[int]bool

	// atConnect is what a device is told the moment it arrives, so a reading
	// the simulation set before the emulator was up is not lost.
	//
	// QEMU takes the cell's first reading as a machine argument and never
	// needed this. Renode has no such argument: without it the converter keeps
	// the constant its model starts at, and the board reports a cell voltage
	// nobody chose - which on a Heltec is about eleven volts and still looks
	// like a working battery meter.
	atConnect *[msgLen]byte
	// noCable is a board with no USB cable in it, told on connecting too.
	noCable bool
	// off is whether the firmware has switched the chip off.
	off bool

	// lamps is what each watched lamp pin was last driven to, and changes how
	// many times it moved, so a flash between two looks is still seen.
	// Nil until a machine has said anything about a lamp.
	lamps   map[int]bool
	changes map[int]int

	ln   net.Listener
	path string
	port int
	done chan struct{}
}

// Every message is eight bytes: a tag and seven of payload. Fixed width
// because several devices read this socket and each has to skip what is not
// its own without knowing how long it was.
const (
	msgLen = 8
	// buttonTag carries a pin and a level. The pin rather than an index into
	// anything, so neither end has to keep a list in step with the other.
	buttonTag = 'B'
	keyTag    = 'K'
	touchTag  = 'T'
	// analogTag carries a converter channel and what it reads, for the parts
	// of a board the simulation drives rather than a person: on these boards,
	// the divider its cell is measured through.
	analogTag = 'A'
	// lampTag comes the other way: a lamp pin and the level the firmware
	// drove it to, from a machine that watches the board's lamps.
	lampTag = 'L'
	// usbTouchTag asks for the 1200-baud touch on the board's own USB port:
	// no payload, because the touch is always the same two requests.
	usbTouchTag = 'U'
	// usbPowerTag says whether a USB cable is powering the board.
	usbPowerTag = 'V'
	// powerOnTag starts the board as from no power at all.
	powerOnTag = 'O'
	// offTag comes the other way: the firmware switched the chip off, or
	// something woke it.
	offTag = 'P'
)

// ListenButtons starts accepting the emulator's connection at path.
func ListenButtons(path string) (*ButtonSender, error) {
	_ = os.Remove(path)
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "unix", path)
	if err != nil {
		return nil, err
	}
	return sender(ln, path), nil
}

// ListenButtonsTCP is the same channel on a loopback port, for an emulator that
// cannot dial a socket file.
//
// Renode is that emulator, and its console is already on TCP for the same
// reason. Nothing else differs: the same eight-byte messages go down it, so a
// board's buttons behave identically whichever machine is underneath - which is
// the whole point of the exercise.
//
// Loopback only. This carries button presses into a simulated node and there is
// no reason for it to leave the machine.
func ListenButtonsTCP() (*ButtonSender, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	b := sender(ln, "")
	if addr, ok := ln.Addr().(*net.TCPAddr); ok {
		b.port = addr.Port
	}
	return b, nil
}

// sender is the half both share: the record of what is held, and the goroutine
// that takes the emulator's connection when it arrives.
func sender(ln net.Listener, path string) *ButtonSender {
	b := &ButtonSender{ln: ln, path: path, done: make(chan struct{}),
		held: map[int]bool{}}
	go b.accept()
	return b
}

// Path is where the emulator should connect.
func (b *ButtonSender) Path() string { return b.path }

// Port is the loopback port it is on instead, for a TCP channel, and zero for
// a socket file.
func (b *ButtonSender) Port() int { return b.port }

// Press holds a button down or lets it go.
//
// down is what a finger does, not what the pin reads: a button with a pull-up
// reads low while it is held, and every board here is wired that way. Keeping
// the translation in one place is what stops a board being drawn permanently
// pressed because somebody inverted it twice.
func (b *ButtonSender) Press(pin int, down bool) error {
	level := byte(1)
	if down {
		level = 0
	}
	if err := b.send([msgLen]byte{buttonTag, byte(pin), level}); err != nil {
		return err
	}
	b.mu.Lock()
	b.held[pin] = down
	b.mu.Unlock()
	return nil
}

// Key types one character at the board's keyboard.
//
// A character rather than a scan code, because that is what this keyboard
// sends: on these boards it is a second microcontroller that has already
// decided what was pressed.
func (b *ButtonSender) Key(ch byte) error {
	if ch == 0 {
		return nil
	}
	return b.send([msgLen]byte{keyTag, ch})
}

// Touch reports where the panel is being touched, or that it is not.
func (b *ButtonSender) Touch(x, y int, down bool) error {
	var d byte
	if down {
		d = 1
	}
	return b.send([msgLen]byte{touchTag,
		byte(x), byte(x >> 8), byte(y), byte(y >> 8), d})
}

// TouchUSB sends the board's own USB port the 1200-baud touch a flasher
// sends to ask for the bootloader, for the firmware to answer as it would.
func (b *ButtonSender) TouchUSB() error {
	return b.send([msgLen]byte{usbTouchTag})
}

// Analog is what one of the board's converter channels reads from now on.
func (b *ButtonSender) Analog(channel int, raw uint16) error {
	msg := [msgLen]byte{analogTag, byte(channel), byte(raw), byte(raw >> 8)}
	b.Preset(channel, raw)
	return b.send(msg)
}

// Preset is that reading, held for whatever connects next rather than sent now.
//
// Called before the emulator exists, which is when the cell's first reading is
// known: a board is placed, its battery state is decided, and only then is a
// machine started to run it.
func (b *ButtonSender) Preset(channel int, raw uint16) {
	msg := [msgLen]byte{analogTag, byte(channel), byte(raw), byte(raw >> 8)}
	b.mu.Lock()
	b.atConnect = &msg
	b.mu.Unlock()
}

// USBPower puts a USB cable in the board, or pulls it out.
func (b *ButtonSender) USBPower(on bool) error {
	b.mu.Lock()
	same := b.noCable == !on
	b.noCable = !on
	b.mu.Unlock()
	if same {
		return nil
	}
	return b.send(usbPowerMsg(on))
}

// PresetUSBPower is USBPower for a board that has not started yet.
func (b *ButtonSender) PresetUSBPower(on bool) {
	b.mu.Lock()
	b.noCable = !on
	b.mu.Unlock()
}

func usbPowerMsg(on bool) [msgLen]byte {
	if on {
		return [msgLen]byte{usbPowerTag, 1}
	}
	return [msgLen]byte{usbPowerTag, 0}
}

// PowerOn starts the board as from no power at all.
func (b *ButtonSender) PowerOn() error {
	return b.send([msgLen]byte{powerOnTag})
}

// Off reports whether the firmware has switched the chip off.
func (b *ButtonSender) Off() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.off
}

// send puts one message to every device listening, and reports whether any
// heard it.
//
// Sent as it is made, with no pacing here. How long a press has to last to be
// noticed is a question about the board being driven - its firmware polls,
// and the emulator runs at a fraction of real speed - so the holding is done
// in the devices, against the guest's own clock. Pacing it here against the
// host's would be the wrong clock and would drag out a swipe as well.
func (b *ButtonSender) send(msg [msgLen]byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.conns) == 0 {
		return errNoButtons
	}
	live := b.conns[:0]
	sent := false
	for _, c := range b.conns {
		if _, err := c.Write(msg[:]); err != nil {
			_ = c.Close()
			continue
		}
		live = append(live, c)
		sent = true
	}
	b.conns = live
	if !sent {
		return errNoButtons
	}
	return nil
}

// Held reports whether a pin is being held down.
func (b *ButtonSender) Held(pin int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.held[pin]
}

// Ready reports whether anything is listening on the other end. A press with
// nothing attached is worth saying out loud rather than swallowing.
func (b *ButtonSender) Ready() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.conns) > 0
}

// Close stops listening and removes the socket.
func (b *ButtonSender) Close() error {
	select {
	case <-b.done:
	default:
		close(b.done)
	}
	err := b.ln.Close()
	if b.path != "" {
		_ = os.Remove(b.path)
	}
	return err
}

func (b *ButtonSender) accept() {
	for {
		conn, err := b.ln.Accept()
		if err != nil {
			return
		}
		b.mu.Lock()
		b.conns = append(b.conns, conn)
		// A board that restarts comes up with its buttons released, whatever
		// they were before, so the record starts again with it.
		b.held = map[int]bool{}
		first, noCable := b.atConnect, b.noCable
		b.off = false
		b.mu.Unlock()
		if first != nil {
			// Best effort, and outside the lock: a device that will not take
			// its first reading is a device the next write will drop anyway.
			_, _ = conn.Write(first[:])
		}
		if noCable {
			msg := usbPowerMsg(false)
			_, _ = conn.Write(msg[:])
		}
		go b.readBack(conn)
	}
}

// readBack takes what the machine says about the board's outputs: its lamps.
// A machine that says nothing - QEMU, which watches none yet - leaves this
// waiting on a read until the connection goes.
func (b *ButtonSender) readBack(conn net.Conn) {
	var msg [msgLen]byte
	for {
		if _, err := io.ReadFull(conn, msg[:]); err != nil {
			return
		}
		if msg[0] == offTag {
			b.mu.Lock()
			b.off = msg[1] != 0
			b.mu.Unlock()
			continue
		}
		if msg[0] != lampTag {
			continue
		}
		pin, lit := int(msg[1]), msg[2] != 0
		b.mu.Lock()
		if b.lamps == nil {
			b.lamps, b.changes = map[int]bool{}, map[int]int{}
		}
		if was, seen := b.lamps[pin]; !seen || was != lit {
			b.changes[pin]++
		}
		b.lamps[pin] = lit
		b.mu.Unlock()
	}
}

// Lamps is each watched lamp pin's level and how many times it has changed,
// or nil when nothing has reported a lamp.
func (b *ButtonSender) Lamps() (lit map[int]bool, changes map[int]int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.lamps == nil {
		return nil, nil
	}
	lit, changes = make(map[int]bool, len(b.lamps)), make(map[int]int, len(b.changes))
	for k, v := range b.lamps {
		lit[k] = v
	}
	for k, v := range b.changes {
		changes[k] = v
	}
	return lit, changes
}

var errNoButtons = errNoButtonsError{}

type errNoButtonsError struct{}

func (errNoButtonsError) Error() string {
	return "firmware: this board is not running, so nothing on it can be worked"
}

// ErrNoButtons is that error, for callers that want to tell it apart from a
// board that has no buttons at all.
func ErrNoButtons() error { return errNoButtons }
