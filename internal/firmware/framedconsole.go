package firmware

// A console that takes its command lines as companion frames.
//
// MeshCore prints text on its serial port and reads text back. A firmware
// built on defmt - mesh-rs is the one in hand - logs binary records instead,
// and its port carries the companion protocol in both directions: with no
// companion app attached, a CMD_RUN_CLI_COMMAND frame is a line for its
// command line, and plain text is not a frame and is dropped. Typed as text,
// every provisioning line and every command somebody typed went nowhere, and
// nothing said so.
//
// Recognised from what the node says, not from a setting: the defmt record
// marker esp-println and mesh-rs's serial logger both put before each record.
// MeshCore's text consoles never send a 0xFF byte. A companion's port carries
// frames that might, but nothing types a command line at a companion through
// TypeLine - its traffic is framed by whoever sends it.

import "bytes"

// defmtMarker opens every log record on such a port.
var defmtMarker = []byte{0xFF, 0x00}

// noteFramed marks the port once its output shows log records. Called with
// the bridge's lock held, on every write, so it stays a single scan.
func (b *Bridge) noteFramed(p []byte) {
	if !b.framed && bytes.Contains(p, defmtMarker) {
		b.framed = true
	}
}

// Framed reports whether this node's console carries binary log records and
// takes its command lines as companion frames.
func (b *Bridge) Framed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.framed
}

// TypeLine sends one line to the node's command line, the way its console
// takes one: as text with a line ending, or as a CMD_RUN_CLI_COMMAND frame on
// a console that takes only frames.
func (b *Bridge) TypeLine(cmd string) error {
	if now, held := b.held(cmd); held {
		if len(now) == 0 {
			return nil
		}
		return b.Type(now)
	}
	if b.Framed() {
		return b.Type(frameLine(cmd))
	}
	return b.Type([]byte(cmd + b.lineEnd()))
}

// lineEnd is what Enter sends. A serial monitor sends a carriage return and a
// newline. A terminal hands a Linux program the newline alone, and one that
// takes either for the end of a line answers the pair twice, the second time
// for an empty command it does not know.
func (b *Bridge) lineEnd() string {
	if b.terminal {
		return "\n"
	}
	return "\r\n"
}
