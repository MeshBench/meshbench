package session

import (
	"sync"
	"time"
)

// scenarioEpoch is the date and time a run starts at until somebody sets it:
// midnight on midwinter's day 2026. After the firmware this build knows, so a
// node's own clock moves forward to it, and the day a solar site is most
// likely to fail. Fixed, so a run repeats.
const scenarioEpoch = 1797811200

// benchClock is the date and time a run stands for. The nodes' own clocks,
// their satellite receivers, the stamps on messages and the sun on every panel
// all read this one, so they cannot disagree about what day it is.
type benchClock struct {
	mu    sync.Mutex
	start time.Time
	jumps []clockJump
	// zone is the place whose local time is shown beside UTC, by its name in
	// the time zone database. Nothing on the mesh reads it: MeshCore keeps UTC.
	zone string
}

// clockJump is the clock put forward part way through a run.
type clockJump struct {
	atMs uint32
	by   time.Duration
}

func (c *benchClock) startsAt() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.start.IsZero() {
		return time.Unix(scenarioEpoch, 0).UTC()
	}
	return c.start
}

func (c *benchClock) setStart(at time.Time) {
	c.mu.Lock()
	c.start, c.jumps = at.UTC(), nil
	c.mu.Unlock()
}

// saved is what a file keeps of the clock: nothing where nobody set it.
func (c *benchClock) saved() (*time.Time, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.start.IsZero() {
		return nil, c.zone
	}
	at := c.start
	return &at, c.zone
}

// load is saved the other way round, for a network being opened.
func (c *benchClock) load(at *time.Time, zone string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.start, c.jumps, c.zone = time.Time{}, nil, zone
	if at != nil {
		c.start = at.UTC()
	}
}

// restart forgets where the clock was moved during a run that is over.
func (c *benchClock) restart() {
	c.mu.Lock()
	c.jumps = nil
	c.mu.Unlock()
}

func (c *benchClock) jump(atMs uint32, by time.Duration) {
	c.mu.Lock()
	c.jumps = append(c.jumps, clockJump{atMs: atMs, by: by})
	c.mu.Unlock()
}

// at is the date and time a moment of the run stands for. A moment before the
// clock was moved keeps the time it had, so a battery's history stays what it
// was.
func (c *benchClock) at(ms float64) time.Time {
	t := c.startsAt().Add(time.Duration(ms * float64(time.Millisecond)))
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, j := range c.jumps {
		if float64(j.atMs) <= ms {
			t = t.Add(j.by)
		}
	}
	return t
}

func (c *benchClock) place() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.zone
}

func (c *benchClock) setPlace(zone string) {
	c.mu.Lock()
	c.zone = zone
	c.mu.Unlock()
}

// runTime is what the clocks on this mesh say now.
//
// It is what a message is stamped with. The stamp goes on the air as part of
// the message, and it is most of what tells two messages with the same words
// apart. Stamped from this computer's clock, two sent a minute apart in a run
// going faster than life could carry the same second, and every repeater took
// the second for a repeat of the first and dropped it.
func (s *Sim) runTime() time.Time {
	if s.eng == nil {
		return s.clock.startsAt()
	}
	return s.clock.at(float64(s.eng.NowMs()))
}

// TimeAt is the date and time a moment of this run stands for.
func (s *Sim) TimeAt(ms float64) time.Time { return s.clock.at(ms) }

// StartsAt is the date and time this bench's runs start at.
func (s *Sim) StartsAt() time.Time { return s.clock.startsAt() }
