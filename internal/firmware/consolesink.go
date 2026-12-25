package firmware

import (
	"io"
	"sync"
)

// A ConsoleSink is where an emulated node's serial output goes.
//
// Two destinations, because they answer different questions and neither can
// stand in for the other. The file is the whole boot chain from the first ROM
// byte, kept whether or not anybody is looking, and is what the board probe
// reads afterwards to decide what a board did. The tee is whoever is looking
// now - the console pane, a companion client, meshcore-cli over TCP - attached
// long after the machine started and detached again while it runs.
//
// The tee is resolved per write rather than captured once. An emulated node's
// serial port changes hands while it runs: the workbench console holds it,
// a client claims it, the claim is released. A writer captured when the pump
// started would go on feeding whoever held the port at boot, which is nobody.
type ConsoleSink struct {
	mu   sync.Mutex
	file io.Writer
	tee  io.Writer

	crashes CrashWatch
}

// NewConsoleSink writes the whole boot chain to file, and a live copy to
// whoever is looking (see SetTee).
func NewConsoleSink(file io.Writer) *ConsoleSink { return &ConsoleSink{file: file} }

func (s *ConsoleSink) Write(p []byte) (int, error) {
	s.mu.Lock()
	tee, file := s.tee, s.file
	s.mu.Unlock()
	if tee != nil {
		// Best effort, as the bridge's own console arm is: a reader that
		// cannot keep up must not stall the node it is reading.
		_, _ = tee.Write(p)
	}
	_, _ = s.crashes.Write(p)
	if file == nil {
		return len(p), nil
	}
	return file.Write(p)
}

// Close lets go of the file. What the node said about crashing is kept, and
// anything it still says goes to whoever is looking.
func (s *ConsoleSink) Close() {
	s.mu.Lock()
	file := s.file
	s.file = nil
	s.mu.Unlock()
	CloseLog(file)
}

// CloseLog closes a node's log where it is something that can be closed.
func CloseLog(log io.Writer) {
	if c, ok := log.(io.Closer); ok {
		_ = c.Close()
	}
}

// SetTee directs a copy of everything the node says at w. Nil stops the copy.
func (s *ConsoleSink) SetTee(w io.Writer) {
	s.mu.Lock()
	s.tee = w
	s.mu.Unlock()
}

// Crash is what the node has said about crashing since it started.
func (s *ConsoleSink) Crash() Crash { return s.crashes.Crash() }
