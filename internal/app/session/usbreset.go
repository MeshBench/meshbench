package session

import (
	"bytes"
	"sync"
	"time"
)

// resetLines is how DTR and RTS reach an ESP32's EN and GPIO0, as a flasher
// drives them. The S3's own USB Serial/JTAG decodes them so, and a bridge
// board's pair of transistors wires them so: RTS high with DTR low holds the
// chip in reset, and DTR high with RTS low holds GPIO0 low.
//
// The chip starts again once the reset is let go, but not at that instant:
// EN rises through an RC, and GPIO0 is read when it gets there. esptool's
// classic reset passes through both lines high on its way from holding the
// reset to holding GPIO0 - which lets EN go - and on a board the GPIO0 it
// reads is the one a few milliseconds later. So the chip is started after
// enSettle, into its bootloader if GPIO0 was held low by then. The S3's own
// USB Serial/JTAG also remembers being asked for the bootloader before the
// reset; a bridge's transistors remember nothing, so on a bridge board a
// line glitch while a port is being opened chooses nothing.
type resetLines struct {
	mu                 sync.Mutex
	dtr, rts, held, dl bool
	pending, bridge    bool
	restart            func(download bool)
	// mute cuts the chip off from the port while it is in reset. The old
	// emulator lives on until the new one is started, and would answer a
	// flasher that has just reset it. May be nil.
	mute   func(bool)
	settle time.Duration
}

// enSettle is how long EN takes to rise after the reset is let go.
const enSettle = 30 * time.Millisecond

func (r *resetLines) set(dtr, rts bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dtr, r.rts = dtr, rts
	if dtr && !rts && !r.bridge {
		r.dl = true
	}
	hold := rts && !dtr
	release := r.held && !hold
	r.held = hold
	if hold {
		r.quiet(true)
	}
	if !release || r.pending {
		return
	}
	r.pending = true
	settle := r.settle
	if settle == 0 {
		settle = enSettle
	}
	time.AfterFunc(settle, func() {
		r.mu.Lock()
		r.pending = false
		if r.held {
			r.mu.Unlock()
			return
		}
		dl := r.dl || (r.dtr && !r.rts)
		r.dl = false
		r.mu.Unlock()
		r.restart(dl)
		r.mu.Lock()
		defer r.mu.Unlock()
		if !r.held && !r.pending {
			r.quiet(false)
		}
	})
}

func (r *resetLines) quiet(on bool) {
	if r.mute != nil {
		r.mute(on)
	}
}

// loading is whether an ESP32 reset into its bootloader has answered a
// flasher since. Until it has, another reset into the bootloader would put it
// back where it already is, and is left out: a reset starts a new emulator,
// which can take longer than the half second a flasher waits before it tries
// again, and a chip started over each time never gets to answer.
type loading struct {
	mu     sync.Mutex
	since  time.Time
	silent bool
}

// loadingPatience is how long a silent bootloader is left alone. One that has
// said nothing for longer is stuck, and a reset is what it needs.
const loadingPatience = 5 * time.Second

// slipEnd opens and closes everything an ESP32's bootloader answers with. Its
// boot messages are plain text and hold none.
const slipEnd = 0xC0

func (l *loading) started(download bool, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.since, l.silent = now, download
}

func (l *loading) heard(p []byte) {
	if bytes.IndexByte(p, slipEnd) < 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.silent = false
}

func (l *loading) still(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.silent && now.Sub(l.since) < loadingPatience
}
