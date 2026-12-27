package main

import (
	"encoding/json"
	"testing"
)

// A view kept with panels docked came back with docking off, so nothing that
// had been docked was on screen.
func TestASavedViewPutsDockingBack(t *testing.T) {
	for _, c := range []struct {
		kept string
		want any
	}{
		{`{"docks":{"build":{}},"docking":true}`, true},
		{`{"docks":{"build":{}},"docking":false}`, false},
		{`{"docks":{"build":{}}}`, nil},
	} {
		var s ShellState
		if err := json.Unmarshal([]byte(c.kept), &s); err != nil {
			t.Fatal(err)
		}
		if got := s.arrangement()["docking"]; got != c.want {
			t.Errorf("%s puts docking back as %v, want %v", c.kept, got, c.want)
		}
	}
}
