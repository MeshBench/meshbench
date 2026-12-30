package engine

import "slices"

// SetKeepEvents says how many of the newest events to keep, and with them what
// each receiver made of their packets. Zero keeps every one. Counts, scores and
// the event log are of the whole run either way.
func (e *Engine) SetKeepEvents(n int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Config.KeepEvents = n
}

// EventsDropped is how many of the oldest events have been let go.
func (e *Engine) EventsDropped() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.dropped
}

// letGoOld drops the oldest events once there are a quarter more than are
// kept, so the copy that frees them is seldom made.
func (e *Engine) letGoOld() {
	e.mu.Lock()
	defer e.mu.Unlock()
	keep := e.Config.KeepEvents
	if keep <= 0 || len(e.events) <= keep+keep/4 {
		return
	}
	gone := len(e.events) - keep
	e.events = slices.Clone(e.events[gone:])
	e.dropped += gone
	oldest := e.events[0].PacketID
	for _, ev := range e.events {
		if ev.PacketID != 0 && (oldest == 0 || ev.PacketID < oldest) {
			oldest = ev.PacketID
		}
	}
	e.Ledger.DropBefore(oldest)
}
