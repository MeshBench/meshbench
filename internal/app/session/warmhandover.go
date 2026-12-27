package session

import (
	"context"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// measuredLinks is what a warm hands the store. replaced is asked there, on the
// goroutine that starts every warm, because a node moved between a warm's last
// look and its result arriving starts another: a small network's second warm can
// be done before the first one's result lands, and the links of the old layout
// then stood over those of the new one for good.
type measuredLinks struct {
	links    []state.Link
	replaced func() bool
}

// finishWarm marks the links measured, unless this warm was stopped or replaced
// first. A warm is cancelled under the same lock, so it is one or the other.
func (s *Sim) finishWarm(ctx context.Context) bool {
	s.warmMu.Lock()
	defer s.warmMu.Unlock()
	if ctx.Err() != nil {
		return false
	}
	s.warmed = true
	return true
}

// replacedWarm is whether another warm has started since this one, rather than
// somebody stopping it.
func (s *Sim) replacedWarm(ctx context.Context) bool {
	s.warmMu.Lock()
	defer s.warmMu.Unlock()
	return ctx.Err() != nil && !s.warmStopped
}
