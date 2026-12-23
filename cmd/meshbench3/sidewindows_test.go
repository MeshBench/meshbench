package main

import (
	"encoding/json"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestASavedWindowOpensOnlyWhereItCanBeReached(t *testing.T) {
	two := []*application.Screen{
		{Bounds: application.Rect{X: 0, Y: 0, Width: 1920, Height: 1080}},
		{Bounds: application.Rect{X: 1920, Y: 0, Width: 2560, Height: 1440}},
	}
	for _, c := range []struct {
		why  string
		x, y int
		on   []*application.Screen
		want bool
	}{
		{"on the second screen", 2400, 200, two, true},
		{"the second screen is unplugged", 2400, 200, two[:1], false},
		{"half off the left edge", -200, 100, two, true},
		{"above every screen", 100, -900, two, false},
		{"no screen known", 100, 100, nil, false},
	} {
		if got := onAScreen(SideWindow{X: c.x, Y: c.y, Width: 520, Height: 760}, c.on); got != c.want {
			t.Errorf("%s: %v", c.why, got)
		}
	}
}

// An arrangement kept before windows were part of one says nothing about
// them, and must leave the open ones alone; one kept with none open closes
// them. The two are told apart by the field being missing.
func TestAnOldArrangementSaysNothingAboutWindows(t *testing.T) {
	var old, none ShellState
	if err := json.Unmarshal([]byte(`{"mode":"run"}`), &old); err != nil || old.Windows != nil {
		t.Errorf("old: %v %v", old.Windows, err)
	}
	raw, _ := json.Marshal(ShellState{Windows: []SideWindow{}})
	if err := json.Unmarshal(raw, &none); err != nil || none.Windows == nil {
		t.Errorf("none open: %v %v", none.Windows, err)
	}
}

func TestEveryDockTabAndTheMapAreSideWindows(t *testing.T) {
	for _, n := range dockTabs {
		if !isSolo("dock:" + n) {
			t.Errorf("dock:%s would outlive Close the extra windows", n)
		}
		if w := (SideWindow{Name: "dock:" + n}).sized(); w.Width <= w.Height {
			t.Errorf("a table opened %d by %d", w.Width, w.Height)
		}
	}
	if !isSolo("map:field") || !isSolo("bench-node:Repeater") {
		t.Error("the map or a board node is not a side window")
	}
}
