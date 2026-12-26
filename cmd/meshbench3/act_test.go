package main

import "testing"

func TestASpaceTypedAtABoardIsKept(t *testing.T) {
	if got := fieldText("text", " "); got != " " {
		t.Errorf("a space typed at a board arrived as %q", got)
	}
	if got := fieldText("node", " Repeater "); got != "Repeater" {
		t.Errorf("a name kept the spaces round it: %q", got)
	}
}
