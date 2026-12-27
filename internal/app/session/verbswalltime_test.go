package session

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
)

func clockSays(t *testing.T, st *state.Store, params any) map[string]any {
	t.Helper()
	v, err := st.Do(context.Background(), "sim.clock", params)
	if err != nil {
		t.Fatal(err)
	}
	return v.(map[string]any)
}

// The day was on the solar panel, the hour on the traffic generator, and the
// nodes were told neither.
func TestTheBenchHasOneClock(t *testing.T) {
	st, s, _ := runningSession(t)
	got := clockSays(t, st, map[string]any{"zone": "Europe/London", "at": "2026-07-01 12:00", "local": true})
	if got["starts"] != "2026-07-01T11:00:00Z" || got["local"] != "2026-07-01T12:00:00+01:00" {
		t.Errorf("noon in a London summer: %v", got)
	}
	if at := s.TimeAt(60_000); !at.Equal(time.Date(2026, 7, 1, 11, 1, 0, 0, time.UTC)) {
		t.Errorf("a minute in, the sun is at %v", at)
	}
	n := repeaterNode("A")
	told := false
	for _, l := range s.provisionLines(n, s.runTime()) {
		told = told || l.Command == "time 1782903600"
	}
	if !told {
		t.Error("the node is not told the bench's time")
	}
}

func TestAClockMovedDuringARunKeepsWhatWentBefore(t *testing.T) {
	var c benchClock
	c.setStart(time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC))
	c.jump(60_000, 12*time.Hour)
	if got := c.at(30_000).Format("15:04:05"); got != "00:00:30" {
		t.Errorf("before the clock was moved it was %s", got)
	}
	if got := c.at(90_000).Format("15:04:05"); got != "12:01:30" {
		t.Errorf("after it was moved it is %s", got)
	}
	c.restart()
	if got := c.at(90_000).Format("15:04:05"); got != "00:01:30" {
		t.Errorf("started again, it is %s", got)
	}
}

func TestAClockThatMakesNoSenseIsRefused(t *testing.T) {
	st, _, _ := runningSession(t)
	for in, want := range map[string]string{"teatime": "want one like", "2020-01-01": "15 May 2024"} {
		if _, err := st.Do(context.Background(), "sim.clock", map[string]any{"at": in}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", in, err)
		}
	}
	if _, err := st.Do(context.Background(), "sim.clock", map[string]any{"zone": "Narnia"}); err == nil {
		t.Error("took a place that is not one")
	}
}

func TestAClockIsSavedWithItsNetwork(t *testing.T) {
	st, _, ctx := runningSession(t)
	clockSays(t, st, map[string]any{"zone": "Europe/London", "at": "2026-07-01 12:00"})
	if _, err := st.Do(ctx, "nodes.place", map[string]any{"name": "A", "kind": "simple-repeater", "lat": 56.2, "lon": -3.2}); err != nil {
		t.Fatal(err)
	}
	path := "summer"
	if _, err := st.Do(ctx, "project.save", path); err != nil {
		t.Fatal(err)
	}
	other, _, ctx2 := runningSession(t)
	if _, err := other.Do(ctx2, "project.open", path); err != nil {
		t.Fatal(err)
	}
	if got := clockSays(t, other, nil); got["starts"] != "2026-07-01T12:00:00Z" || got["zone"] != "Europe/London" {
		t.Errorf("opened again it starts at %v in %v", got["starts"], got["zone"])
	}
}
