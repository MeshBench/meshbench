package engine

import "time"

// WallTime is the date and time of day the run has reached: where its clock
// was set, and how far it has run since.
func (e *Engine) WallTime() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.wallLocked()
}

func (e *Engine) wallLocked() time.Time {
	return e.Config.Epoch.Add(time.Duration(e.nowMs) * time.Millisecond)
}

// MoveClock puts the run's date and time on by a stretch, and tells every
// board with a satellite receiver, which would otherwise set itself back.
func (e *Engine) MoveClock(by time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Config.Epoch = e.Config.Epoch.Add(by)
	for _, n := range e.nodes {
		if n.Firmware != nil {
			setReceiver(n.Firmware.Backend, e.wallLocked())
		}
	}
}

// setReceiver sets the time a board's satellite receiver reports, where it has
// one.
func setReceiver(backend any, at time.Time) {
	if r, ok := backend.(interface{ SetReceiverTime(time.Time) }); ok && at.Year() > 1970 {
		r.SetReceiverTime(at)
	}
}
