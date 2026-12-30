package board

import (
	"fmt"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// wiringRows is how the radio, the console and the flash are soldered down.
//
// Nothing reads the radio's own lines back, but a chip that has taken its
// settings proves the ones it needed to take them, and saying so is better
// than a column of dashes.
func wiringRows(s subject) []row {
	var out []row
	b := s.board
	proven := func(name, where, why string) {
		r := row{Group: "Wiring", Name: name, Where: where, Expected: "reaches the radio",
			Found: s.idle(), Verdict: isWaiting, Why: why}
		if s.up() {
			r.Found, r.Verdict = "the radio took its settings", isFine
		}
		out = append(out, r)
	}
	const nss = "Marks where each command to the radio starts and ends. Wired wrong, the driver " +
		"reports that there is no chip."
	if q := b.QEMU; q != nil {
		if q.NSS != 0 {
			proven("Radio select (NSS)", s.pin(q.NSS), nss)
		}
		if q.Busy != 0 {
			proven("Radio busy (BUSY)", s.pin(q.Busy),
				"The firmware waits on this line before it speaks to the radio again.")
		}
	}
	if n := b.Renode; n != nil {
		proven("Radio select (NSS)", s.pin(flat(n.NssPort, n.NssPin)), nss)
	}
	out = append(out, consoleRow(s))
	if b.Renode != nil && b.Renode.QSPI != nil {
		f := b.Renode.QSPI
		r := row{Group: "Wiring", Name: "External flash", Where: "QSPI",
			Expected: fmt.Sprintf("%s, %d MB", f.Part, f.SizeBytes>>20), Found: "modelled", Verdict: isFine,
			Why: "Where an over-the-air update waits before the board restarts into it."}
		if !s.stat.Running {
			r.Found, r.Verdict = s.idle(), isWaiting
		}
		out = append(out, r)
	}
	return out
}

func consoleRow(s subject) row {
	b := s.board
	r := row{Group: "Wiring", Name: "Console", Where: "UART0", Expected: "a rate the firmware sets",
		Why: "Read from the serial port as the firmware set it up. The bootloader may have used " +
			"another rate before it."}
	usb := (b.QEMU != nil && b.QEMU.ConsoleOnUSB) || (b.Renode != nil && b.Renode.ConsoleOnUSB)
	switch {
	case usb:
		r.Where, r.Expected, r.Found, r.Verdict = "USB", "no rate", "no rate", isFine
		r.Why = "The console is the board's own USB port, which has no line rate: whatever a " +
			"terminal asks for is ignored at both ends."
	case !s.stat.Running:
		r.Found, r.Verdict = s.idle(), isWaiting
	case s.stat.Radio.ConsoleBaud == 0:
		r.Found, r.Verdict = "not reported", isUnwatched
	default:
		r.Found, r.Verdict = fmt.Sprintf("%d baud", s.stat.Radio.ConsoleBaud), isFine
	}
	return r
}

// partRows is what the board carries that a person sees or presses.
func partRows(s subject) []row {
	p := s.board.Hardware
	if p == nil {
		return nil
	}
	var out []row
	if p.Screen != nil {
		out = append(out, screenRow(s, *p.Screen))
	}
	for _, part := range p.Parts {
		out = append(out, partRow(s, part))
	}
	return out
}

func screenRow(s subject, sc hw.Screen) row {
	r := row{Group: "Parts", Name: "Screen", Where: fmt.Sprintf("%s %#02x", sc.Bus, sc.Addr),
		Expected: fmt.Sprintf("%s, %d×%d %s", sc.Controller, sc.WidthPx, sc.HeightPx, sc.Ink),
		Why:      "What the firmware drew, without the panel's own backlight or viewing angle."}
	if sc.Bus == hw.BusSPI {
		r.Where = "SPI, select " + s.pin(sc.CS)
	}
	drawn := s.stat.Screen
	switch {
	case !engine.ScreenModelled(*s.board):
		r.Found, r.Verdict = "no display behind it", isUnmodelled
		r.Why = "The emulator has no model of this panel, so nothing is ever drawn. That is a " +
			"gap here, not something the firmware did."
	case drawn != nil:
		r.Found, r.Verdict = fmt.Sprintf("%d×%d drawn", drawn.Width, drawn.Height), isFine
		if !drawn.On {
			r.Found += ", asleep"
			r.Why = "The firmware puts the screen to sleep after a while. A button wakes it."
		}
	case s.up():
		r.Found, r.Verdict = "nothing drawn yet", needsLook
		r.Why = "The radio is up and the screen is still blank, which on this board usually " +
			"means the build has no display support or drives another panel."
	default:
		r.Found, r.Verdict = s.idle(), isWaiting
	}
	return r
}

func partRow(s subject, part hw.Part) row {
	r := row{Group: "Parts", Name: title(part.Kind, part.Name), Where: s.where(part), Expected: part.Kind.String()}
	switch part.Kind {
	case hw.Button, hw.Ball, hw.Keys, hw.Touch:
		r.Found, r.Verdict = "worked from the window", isUnwatched
		r.Why = "Pressing it here moves the real line into the firmware. Nothing reports back " +
			"what the firmware made of it."
	case hw.Lamp:
		lampFound(s, part, &r)
	case hw.Meter:
		r.Why = "The battery's voltage as the board's own divider presents it. It follows the " +
			"battery the node is given, and reads a full one where it is given none."
		r.See = "node.power"
		if _, has := engine.MeterModelled(*s.board); has {
			r.Found, r.Verdict = "reads a full battery", isFine
			if s.spec.CellV > 0 {
				r.Found = fmt.Sprintf("reads %.2f V", s.spec.CellV)
			}
		} else {
			r.Found, r.Verdict = "no converter behind it", isUnmodelled
			r.Why = "Nothing models the converter this pin is on. A firmware that starts a " +
				"reading and waits for it waits for ever."
		}
	case hw.Card:
		r.Found, r.Verdict, r.See = "card in", isFine, "node.card"
		if s.spec.Card == scenario.CardEmpty {
			r.Found = "empty"
		}
		r.Why = "Shares its wires with the radio and the screen, and is told apart by its own select."
	case hw.GPS:
		r.Found, r.Verdict = "told where the node is", isFine
		r.Why = "It reports the node's own position, so moving the node moves it."
	}
	return r
}

func lampFound(s subject, part hw.Part, r *row) {
	r.Why = "The level the firmware drove it to, followed from inside the machine."
	lamp, seen := s.stat.Lamps[part.Pin]
	switch {
	case !engine.LampsWatched(*s.board):
		r.Found, r.Verdict = "nothing watches this pin", isUnwatched
		r.Why = "This emulator does not report the pin's level, so off and unknown would look the same."
	case !s.stat.Running:
		r.Found, r.Verdict = s.idle(), isWaiting
	case !seen:
		r.Found, r.Verdict = "not driven yet", isWaiting
	case lamp.Lit:
		r.Found, r.Verdict = fmt.Sprintf("lit, changed %d times", lamp.Changes), isFine
	default:
		r.Found, r.Verdict = fmt.Sprintf("off, changed %d times", lamp.Changes), isFine
	}
}

// title is the part's name with its kind, unless the board's own name for it
// already says what it is.
func title(k hw.PartKind, name string) string {
	if k == hw.GPS {
		return "GPS " + name
	}
	kind := k.String()
	if name == "" || name == kind {
		return capital(kind)
	}
	return capital(name) + " " + kind
}

func capital(s string) string {
	if s == "" {
		return s
	}
	c := s[0]
	if c >= 'a' && c <= 'z' {
		c -= 'a' - 'A'
	}
	return string(c) + s[1:]
}

func (s subject) where(part hw.Part) string {
	switch {
	case part.Bus == hw.BusI2C:
		return fmt.Sprintf("I2C %#02x", part.Addr)
	case len(part.Pins) > 0:
		out := ""
		for i, p := range part.Pins {
			if i > 0 {
				out += ", "
			}
			out += s.pin(p)
		}
		return out
	case part.Pin == hw.PinNone:
		return ""
	}
	return s.pin(part.Pin)
}

// pin names a line the way the board's own documentation does: P1.10 on an
// nRF52, and a GPIO number on an ESP32.
func (s subject) pin(n int) string { return pinOn(s.board, n) }

func pinOn(b *hw.Board, n int) string {
	if b != nil && b.Renode != nil {
		return fmt.Sprintf("P%d.%02d", n/32, n%32)
	}
	return fmt.Sprintf("GPIO %d", n)
}

// flat is a Renode port and pin as the one number the board's variant uses.
func flat(port string, pin int) int {
	if port == "gpio1" {
		return 32 + pin
	}
	return pin
}

// packetPin is where DIO1 is wired, or nothing for a node that has no board.
func packetPin(b *hw.Board) string {
	switch {
	case b == nil:
		return ""
	case b.Renode != nil:
		return pinOn(b, flat(b.Renode.IrqPort, b.Renode.IrqPin))
	case b.QEMU != nil && b.QEMU.DIO1 != 0:
		return pinOn(b, b.QEMU.DIO1)
	}
	return ""
}
