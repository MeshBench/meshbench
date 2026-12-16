package main

import "testing"

// A clock that passed the target while the mesh came up stops there; it is
// never sent a negative run, which sim.run reads as its ten-second default.
func TestRunToNeverAsksForANegativeRun(t *testing.T) {
	if ms, passed := runFor(600, 590); passed || ms != 10000 {
		t.Errorf("ten seconds short: %v ms, passed=%v", ms, passed)
	}
	if ms, passed := runFor(600, 604); !passed || ms != 0 {
		t.Errorf("four seconds past: %v ms, passed=%v; want passed", ms, passed)
	}
}
