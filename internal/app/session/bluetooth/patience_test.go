package bluetooth

import (
	"sync/atomic"
	"testing"
	"time"
)

type fakeRun struct{ ms atomic.Uint32 }

func (r *fakeRun) NowMs() uint32 { return r.ms.Load() }

// A board on a slow computer is waited for in its own time, not the wall's.
func TestABoardIsWaitedForInTheRunsTime(t *testing.T) {
	run := &fakeRun{}
	never := func() bool { return false }
	ctx, cancel := patience(run, 400*time.Millisecond, never)
	defer cancel()
	// A tenth of the pace: well past the wait by the wall, and short of it in the run.
	for i := 0; i < 7; i++ {
		time.Sleep(100 * time.Millisecond)
		run.ms.Add(10)
	}
	if ctx.Err() != nil {
		t.Fatal("gave up after 70 ms of the board's own time")
	}
	run.ms.Add(1000)
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Error("still waiting after the board had its time")
	}
}

// Nor is it waited for once nobody wants it, or the run has stopped.
func TestTheWaitEndsWithTheConnectionOrTheRun(t *testing.T) {
	var closed atomic.Bool
	asked, cancel := patience(&fakeRun{}, time.Hour, closed.Load)
	defer cancel()
	closed.Store(true)
	stood, stop := patience(&fakeRun{}, 300*time.Millisecond, func() bool { return false })
	defer stop()
	for what, ctx := range map[string]<-chan struct{}{"disconnecting": asked.Done(), "a run standing still": stood.Done()} {
		select {
		case <-ctx:
		case <-time.After(2 * time.Second):
			t.Errorf("%s did not end the wait", what)
		}
	}
}
