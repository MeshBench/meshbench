package session

import (
	"math"
	"testing"
)

func TestWindowRateCoversTheSpanAndRestartsWithTheRun(t *testing.T) {
	var h Window
	if _, ok := h.Rate(0, 0, 60000); ok {
		t.Fatal("one point has no rate")
	}
	// 2 a second for 90 s, then 30 more over the next 30 s: the last minute
	// runs from 60 s, at 120, to 120 s, at 210, so 1.5 a second.
	for s := 1.0; s <= 90; s++ {
		h.Rate(s*1000, s*2, 60000)
	}
	v, ok := h.Rate(120000, 180+30, 60000)
	if !ok || math.Abs(v*1000-1.5) > 0.01 {
		t.Fatalf("rate over the last minute = %v/s, want 1.5", v*1000)
	}
	// The clock went back: a new run, so no rate until it has two points.
	if _, ok := h.Rate(500, 3, 60000); ok {
		t.Fatal("a run that restarted kept the old history")
	}
}

// A board that was reset counts from nothing again, and its rate was drawn as
// "-199 /min" until the minute before the reset had passed.
func TestWindowRateIsNeverNegativeAfterARestart(t *testing.T) {
	var h Window
	h.Rate(1000, 500, 60000)
	h.Rate(2000, 900, 60000)
	if v, ok := h.Rate(3000, 10, 60000); ok {
		t.Fatalf("a total that went back gave a rate of %v", v)
	}
	if v, ok := h.Rate(4000, 30, 60000); !ok || math.Abs(v*1000-20) > 0.01 {
		t.Fatalf("rate since the restart = %v/s, want 20", v*1000)
	}
}
