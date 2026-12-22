package emulated

import (
	"io"
	"path/filepath"
)

// HasConsole is true once the emulator publishes a serial port we hold open:
// QEMU on a socket file, Renode on a server terminal.
//
// It is a question about the port and not about the emulator, which is why it
// asks the field rather than the backend. A board whose firmware prints over
// USB gets no port from Renode, because nothing there models a USB device, and
// answering yes for it would leave the console pane, provisioning and the fleet
// commands all typing into a machine that cannot hear them.
func (e *EmulatedNode) HasConsole() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.serial != nil
}

// ConsoleIn is the node's serial port. An emulated node carries its own, rather
// than the console frames the native shim answers on the bridge.
func (e *EmulatedNode) ConsoleIn() io.Writer {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.serial == nil {
		return nil
	}
	return e.serial
}

// ListensLate reports a board whose serial port takes bytes before its firmware
// is there to read them, which is an ESP32's. An nRF52's console is a USB
// device, and nothing reaches it until the firmware has brought it up. usb says
// that port is the chip's own USB one rather than UART0.
func (e *EmulatedNode) ListensLate() (late, usb bool) {
	late = e.Emulator == QEMU
	return late, late && e.ConsoleOnUSB
}

// TeeConsole sends a copy of everything the node says on its serial port to w,
// on top of the log file it always writes. Nil stops the copy.
//
// This is how an emulated node's output reaches the things that read a native
// node's: the console pane, a companion client, meshcore-cli over TCP. Without
// it the port was readable only by opening the log file afterwards, so every
// emulated board was write-only to everything in the application that tried to
// listen to it - which read as a board that had no serial port at all.
func (e *EmulatedNode) TeeConsole(w io.Writer) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.console != nil {
		e.console.SetTee(w)
	}
}

// Stop and stopLocked live in emulated_reap.go, beside the bounded wait they
// depend on to reap what they kill.

// serialPorts are the QEMU serial ports, in the order the machine numbers
// them: UART0, UART1, then the USB Serial/JTAG. Which one the console goes to
// depends on where this board's firmware put Serial, and the others are filled
// in so the count still lands the console where it is meant to.
//
// UART0 keeps a log of its own where the console is on USB. The ROM bootloader
// prints there before any of this is configured, and that output - the reset
// reason, the load addresses, the entry point - is what says whether a board
// started at all, which is the question asked of one that says nothing after.
func (e *EmulatedNode) serialPorts() []string {
	var args []string
	if e.ConsoleOnUSB {
		args = append(args, "-serial", "file:"+filepath.Join(e.Dir, romLogName))
	} else {
		args = append(args, "-serial", "chardev:con")
	}
	switch {
	case e.GPSPath != "":
		// The receiver is on the second port, which is the one its variant opens.
		args = append(args,
			"-chardev", "socket,id=gps,path="+e.GPSPath+",server=on,wait=off",
			"-serial", "chardev:gps")
	case e.ConsoleOnUSB:
		args = append(args, "-serial", "null")
	}
	if e.ConsoleOnUSB {
		args = append(args, "-serial", "chardev:con")
	}
	return args
}
