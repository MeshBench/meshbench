package main

import "testing"

// A date typed on a breadboard went to the session as a node's name.
func TestADateIsNotANodesName(t *testing.T) {
	if nodeParam("sim.clock", "at") {
		t.Error("the clock's date is taken for a node")
	}
	if !nodeParam("antenna.aim", "at") {
		t.Error("the node an antenna is aimed at is not taken for one")
	}
}
