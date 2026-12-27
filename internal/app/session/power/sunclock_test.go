package power

import (
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/world/weather"
)

// A date the archive has not reached has no measured light of its own.
func TestTheSunFollowsTheBenchClock(t *testing.T) {
	last := weather.LatestFullYear(time.Now())
	start := time.Date(last+3, 2, 28, 23, 30, 0, 0, time.UTC)
	wr := &wiring{clock: func(ms float64) time.Time { return start.Add(time.Duration(ms) * time.Millisecond) }}
	if got, want := wr.sunAt(0), time.Date(last, 2, 28, 23, 30, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("the sun is at %v, want %v", got, want)
	}
	if _, err := applyWiring(map[string]any{"day": "2025-06-20"}, wr); err != nil {
		t.Fatal(err)
	}
	if got := wr.sunAt(0).Format("2006-01-02 15:04"); got != "2025-06-20 23:30" {
		t.Errorf("a day of its own: %s", got)
	}
}
