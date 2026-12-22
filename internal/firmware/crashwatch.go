package firmware

import (
	"bytes"
	"regexp"
	"strings"
	"sync"
)

// Crash is what a board's own console said about it falling over.
type Crash struct {
	// Count is how many times it panicked or failed an assertion since it
	// started; zero is a board that has not.
	Count int
	// Last is the last such line, whole: the file and expression are often
	// placeholders, because the panic handler turns the flash cache off
	// before printing, so it is kept as said rather than parsed.
	Last string
	// Reason is what ESP-IDF named the panic - the words in brackets after
	// "panic'ed" - or what Zephyr gave as the cause, or "assert failed".
	Reason string
}

var (
	guruLine   = regexp.MustCompile(`Guru Meditation Error: Core\s+\d+ panic'ed \(([^)]*)\)`)
	assertText = []byte("assert failed:")
	// Zephyr reports in two lines: the processor's cause, on an Xtensa part,
	// and then the fatal error, which every part prints.
	zephyrCause = regexp.MustCompile(`\bEXCCAUSE \d+ \(([^)]*)\)`)
	zephyrFatal = regexp.MustCompile(`>>> ZEPHYR FATAL ERROR \d+: (.*)`)
)

// CrashWatch reads a console as it goes past and keeps what it says about
// crashing.
//
// Read live rather than from the log afterwards, because a board that panics
// restarts by itself and looks, from outside, like a board that is running:
// its emulator is up, its clock moves, and its card said "running" through
// a loop of the same panic every seven seconds.
type CrashWatch struct {
	mu      sync.Mutex
	partial []byte
	cause   string
	crash   Crash
}

// Write takes console output in whatever pieces it arrives in.
func (w *CrashWatch) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.partial = append(w.partial, p...)
	for {
		i := bytes.IndexByte(w.partial, '\n')
		if i < 0 {
			break
		}
		w.line(w.partial[:i])
		w.partial = w.partial[i+1:]
	}
	// A console that never ends a line is not allowed to grow this for ever.
	if len(w.partial) > 4096 {
		w.partial = w.partial[len(w.partial)-512:]
	}
	return len(p), nil
}

func (w *CrashWatch) line(l []byte) {
	if m := guruLine.FindSubmatch(l); m != nil {
		w.crash.Count++
		w.crash.Reason = string(m[1])
		w.crash.Last = strings.TrimSpace(string(l))
		return
	}
	if m := zephyrCause.FindSubmatch(l); m != nil {
		w.cause = string(m[1])
		return
	}
	if m := zephyrFatal.FindSubmatch(l); m != nil {
		w.crash.Count++
		w.crash.Reason, w.cause = w.cause, ""
		if w.crash.Reason == "" {
			w.crash.Reason = strings.TrimSpace(string(m[1]))
		}
		w.crash.Last = strings.TrimSpace(string(l))
		return
	}
	if bytes.HasPrefix(bytes.TrimSpace(l), assertText) {
		w.crash.Count++
		w.crash.Reason = "assert failed"
		w.crash.Last = strings.TrimSpace(string(l))
	}
}

// Crash is what the console has said so far.
func (w *CrashWatch) Crash() Crash {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.crash
}
