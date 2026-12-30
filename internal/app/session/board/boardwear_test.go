package board

import (
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
)

func TestDaysLeftFollowsThisRun(t *testing.T) {
	c := firmware.Wear{Busiest: 400, Run: 100, Rated: 10_000}
	if got := daysLeft(c, 24*time.Hour); got != 96.0 {
		t.Errorf("100 erases a day with 9,600 left: %v days, want 96", got)
	}
	if got := daysLeft(c, time.Minute); got != nil {
		t.Errorf("a minute is too short to say, but %v", got)
	}
	if got := daysLeft(firmware.Wear{Busiest: 400, Rated: 10_000}, 24*time.Hour); got != nil {
		t.Errorf("nothing erased this run, but %v", got)
	}
	if got := daysLeft(firmware.Wear{Busiest: 12_000, Run: 1, Rated: 10_000}, 24*time.Hour); got != 0.0 {
		t.Errorf("past its rating: %v, want 0", got)
	}
}
