package main

import (
	"testing"
	"time"
)

// At speed 1 a second of simulated time takes a second of wall time; at 10 it
// takes a tenth; at 0 nothing waits beyond a yield.
func TestPacerHoldsSimulatedTimeToTheWallClock(t *testing.T) {
	for _, c := range []struct {
		speed float64
		want  time.Duration
	}{{1, time.Second}, {10, 100 * time.Millisecond}, {0, time.Millisecond}} {
		wall := time.Unix(1000, 0)
		var slept time.Duration
		p := &pacer{speed: c.speed, wall0: wall, sim0: 5000,
			nowFn:   func() time.Time { return wall },
			sleepFn: func(d time.Duration) { slept += d }}
		p.wait(6000)
		if slept != c.want {
			t.Errorf("speed %v: slept %v after one simulated second, want %v", c.speed, slept, c.want)
		}
	}
}

// When the engine is already behind the wall clock, nothing sleeps.
func TestPacerDoesNotSleepWhenBehind(t *testing.T) {
	wall := time.Unix(1000, 0)
	p := &pacer{speed: 1, wall0: wall, sim0: 0,
		nowFn:   func() time.Time { return wall.Add(3 * time.Second) },
		sleepFn: func(d time.Duration) { t.Fatalf("slept %v while behind", d) }}
	p.wait(2000)
}

// Behind, the lag is absorbed rather than repaid: once the engine is quick
// again, a simulated second still takes a wall second instead of none while
// it races to catch up.
func TestPacerDoesNotRaceToRepayALag(t *testing.T) {
	wall := time.Unix(1000, 0)
	var slept time.Duration
	p := &pacer{speed: 1, wall0: wall, sim0: 0,
		nowFn:   func() time.Time { return wall },
		sleepFn: func(d time.Duration) { slept += d }}
	wall = wall.Add(5 * time.Second) // the engine took five seconds over one
	p.wait(1000)
	p.wait(2000) // and then one simulated second, computed instantly
	if slept != time.Second {
		t.Errorf("slept %v for the second after the lag, want 1s", slept)
	}
}
