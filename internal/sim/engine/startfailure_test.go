package engine

import (
	"errors"
	"fmt"
	"testing"
)

// Seen on screen: "engine: firmware on 0 of 1 nodes; 1 failed, first: start
// RAK 4631: firmware: start RAK 4631 (emulated): firmware: this board runs on
// SoftDevice s140 v6.1.1, which has not been fetched".
func TestAFailedStartGivesTheReasonAndNotTheLayers(t *testing.T) {
	cause := errors.New("firmware: this board runs on SoftDevice s140 v6.1.1, which has not been fetched")
	first := fmt.Errorf("start RAK 4631: %w", fmt.Errorf("firmware: start RAK 4631 (emulated): %w", cause))
	const why = "this board runs on SoftDevice s140 v6.1.1, which has not been fetched"
	if got := (startFailure{down: 1, first: first}).Error(); got != why {
		t.Errorf("one node: %q", got)
	}
	if got := (startFailure{up: 9, down: 2, first: first}).Error(); got != "2 of 11 nodes did not start. The first: "+why {
		t.Errorf("a mesh: %q", got)
	}
	if !errors.Is(startFailure{down: 1, first: first}, cause) {
		t.Error("the cause is no longer underneath")
	}
	kept := fmt.Errorf("Hill: %w", errors.New("firmware: never connected within 40s"))
	if got := inWords(kept); got != "Hill: never connected within 40s" {
		t.Errorf("a node named by itself: %q", got)
	}
}
