package firmware

import (
	"bytes"
	"regexp"
	"strings"
	"sync"
	"time"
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
	// Quiet is a board that said nothing about why: a release build with its
	// log off prints no panic, and is only seen to start over and over. Count
	// is then its restarts.
	Quiet bool
}

// A board is let restart itself: a settings change or a typed reboot does it
// once. quietLoop restarts in a row, none having run for bootLasts, is a board
// going round in circles.
const (
	quietLoop = 3
	bootLasts = time.Minute
)

var (
	guruLine   = regexp.MustCompile(`Guru Meditation Error: Core\s+\d+ panic'ed \(([^)]*)\)`)
	assertText = []byte("assert failed:")
	// romReset is the first thing an ESP32's ROM prints at every start, whatever
	// it is about to run.
	romReset = regexp.MustCompile(`^rst:0x[0-9a-f]+ \([A-Z0-9_]+\)`)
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
	// booted is when the ROM last started the chip, and short how many starts
	// in a row came too soon after the one before.
	booted time.Time
	short  int
	now    func() time.Time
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
	if m := romReset.Find(bytes.TrimSpace(l)); m != nil {
		w.restarted(string(m))
		return
	}
	if m := guruLine.FindSubmatch(l); m != nil {
		w.panicked()
		w.crash.Reason = string(m[1])
		w.crash.Last = strings.TrimSpace(string(l))
		return
	}
	if m := zephyrCause.FindSubmatch(l); m != nil {
		w.cause = string(m[1])
		return
	}
	if m := zephyrFatal.FindSubmatch(l); m != nil {
		w.panicked()
		w.crash.Reason, w.cause = w.cause, ""
		if w.crash.Reason == "" {
			w.crash.Reason = strings.TrimSpace(string(m[1]))
		}
		w.crash.Last = strings.TrimSpace(string(l))
		return
	}
	if bytes.HasPrefix(bytes.TrimSpace(l), assertText) {
		w.panicked()
		w.crash.Reason = "assert failed"
		w.crash.Last = strings.TrimSpace(string(l))
	}
}

// panicked counts a crash the board explained, which replaces a count of
// restarts it did not.
func (w *CrashWatch) panicked() {
	if w.crash.Quiet {
		w.crash = Crash{}
	}
	w.crash.Count++
}

// restarted counts a start of the chip. The first is the board being switched
// on, and one that ran for a while first is nobody's loop.
func (w *CrashWatch) restarted(said string) {
	now := time.Now
	if w.now != nil {
		now = w.now
	}
	at := now()
	if !w.booted.IsZero() && at.Sub(w.booted) < bootLasts {
		w.short++
	} else {
		w.short = 0
	}
	w.booted = at
	// A panic that was printed says more than the restart after it.
	if w.short >= quietLoop && (w.crash.Count == 0 || w.crash.Quiet) {
		w.crash = Crash{Count: w.short, Last: said, Reason: "no reason printed", Quiet: true}
	}
}

// Crash is what the console has said so far.
func (w *CrashWatch) Crash() Crash {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.crash
}
