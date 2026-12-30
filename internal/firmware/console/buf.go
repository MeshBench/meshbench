// A node's console, kept where anything can read it.
//
// This lived with the interface, so the only way to see what a repeater printed
// was to open the imgui workbench. The buffer never needed a window: it is an
// io.Writer the firmware bridge writes into and a slice of lines somebody
// reads back.
package console

import (
	"fmt"
	"strings"
	"sync"

	"github.com/MeshBench/meshbench/internal/firmware"
)

type Buf struct {
	// Bridge is what this buffer is listening to, so a rebuilt engine gets a
	// fresh buffer attached to its new Bridge rather than a stale one.
	Bridge *firmware.Bridge
	// Input is the half-typed command. Per node, not per panel: the same node's
	// console in the bottom tab and in its own window is the same terminal.
	Input string
	// nowMs is the simulated clock at the moment output arrives, written
	// before each step and read by the bridge's goroutine as output lands.
	//
	// Behind the mutex, and reached through SetNow: it is written by whoever
	// steps the engine and read by the goroutine draining a serial port, and
	// an exported field was written by nobody at all - every line in the Gio
	// build's console was stamped 0.000.
	nowMs uint32

	mu      sync.Mutex
	lines   []string
	partial string
	// log reads a console of binary records as text, once the bridge has
	// seen that this node's is one.
	log *binaryLog
	// Defmt is the firmware's format strings, read from the ELF its build
	// names as its symbols, so a binary log reads as the lines its author
	// wrote. Nil shows what text a record carries.
	Defmt *DefmtTable
}

// MaxLines is how much scrollback a node keeps.
//
// A repeater left running prints indefinitely, and an unbounded buffer turns a
// long scenario into a memory leak that shows up as the window slowing down.
const MaxLines = 2000

// MaxPartial bounds the not-yet-newline-terminated tail of a node's output.
//
// Unlike lines, which MaxLines already caps, this had no limit at all: a
// print loop that never emits a newline - a raw progress indicator, or a
// framing error that eats one - grew it without bound for as long as the node
// kept running.
const MaxPartial = 4096

func (c *Buf) Write(p []byte) (int, error) {
	framed := c.Bridge != nil && c.Bridge.Framed()
	c.mu.Lock()
	defer c.mu.Unlock()

	in := string(p)
	if framed {
		if c.log == nil {
			// What came before was a record read as text: a fragment.
			c.log, c.partial = &binaryLog{table: c.Defmt}, ""
			c.lines = append(c.lines, fmt.Sprintf("%8.3f  (%s)", float64(c.nowMs)/1000,
				"this firmware logs binary records and takes commands as frames: "+
					"its log is shown as text and what is typed here is sent framed"))
		}
		in = c.log.feed(p)
	}
	c.partial += strings.ReplaceAll(in, "\r\n", "\n")
	for {
		i := strings.IndexByte(c.partial, '\n')
		if i < 0 {
			break
		}
		// Stamped with simulated time as it arrives. The value of four open
		// consoles is reading them at one instant, which is impossible with
		// four terminal windows and impossible here without this.
		line := strings.TrimRight(c.partial[:i], "\r")
		c.lines = append(c.lines, fmt.Sprintf("%8.3f  %s", float64(c.nowMs)/1000, line))
		c.partial = c.partial[i+1:]
	}
	// Overflow is dropped from the front, the same rule lines above apply when
	// they run past MaxLines: the bytes worth keeping are the ones nearest the
	// prompt that has not arrived yet, not the ones already scrolled past.
	if n := len(c.partial) - MaxPartial; n > 0 {
		c.partial = c.partial[n:]
	}
	if n := len(c.lines) - MaxLines; n > 0 {
		c.lines = append(c.lines[:0], c.lines[n:]...)
	}
	return len(p), nil
}

// snapshot returns the scrollback plus whatever has arrived since the last
// newline, so a prompt with no line ending is still visible.
func (c *Buf) Snapshot() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.lines), len(c.lines)+1)
	copy(out, c.lines)
	if c.partial != "" {
		out = append(out, c.partial)
	}
	return out
}

// mark notes where the log currently ends, so linesSince can attribute what a
// command produced. Fleet dispatch depends on this pair.
func (c *Buf) Mark() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.lines)
}

func (c *Buf) LinesSince(mark int) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if mark > len(c.lines) {
		return nil
	}
	out := make([]string, len(c.lines)-mark)
	copy(out, c.lines[mark:])
	return out
}

func (c *Buf) Echo(line string) {
	c.mu.Lock()
	c.lines = append(c.lines, fmt.Sprintf("%8.3f  > %s", float64(c.nowMs)/1000, line))
	c.mu.Unlock()
}

// Note adds a line of MeshBench's own under the firmware's output, stamped
// like the rest and bracketed so it cannot be read as something the node said.
func (c *Buf) Note(line string) {
	c.mu.Lock()
	c.lines = append(c.lines, fmt.Sprintf("%8.3f  (%s)", float64(c.nowMs)/1000, line))
	c.mu.Unlock()
}

// drawConsole is the selected node's serial console.
//
// A real UART. The point of running real firmware is that its own command
// interface is how a node is configured, and a workbench that cannot reach it
// can build a mesh but not administer one. Everything below the Input box came
// out of the firmware; nothing here composes a reply.

// SetNow tells the buffer what the clock reads, before the step that will
// produce the output it stamps.
func (c *Buf) SetNow(ms uint32) {
	c.mu.Lock()
	c.nowMs = ms
	c.mu.Unlock()
}
