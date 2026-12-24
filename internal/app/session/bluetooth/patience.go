package bluetooth

import (
	"context"
	"time"
)

// runClock is the run's own time, which a board boots in.
type runClock interface{ NowMs() uint32 }

// patience is a context that lasts until the run has gone forward by wait. An
// emulated board boots in the run's time, not the computer's: on a slow one
// that runs it at an eighth of the pace, two minutes by the wall held fifteen
// seconds of the board's, and it was given up on before its radio was up. It
// ends too when done says there is no more to wait for, and when the run has
// stood still for as long by the wall.
func patience(run runClock, wait time.Duration, done func() bool) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer cancel()
		const look = 100 * time.Millisecond
		tick := time.NewTicker(look)
		defer tick.Stop()
		last, moved, gone := run.NowMs(), time.Now(), time.Duration(0)
		for gone < wait && time.Since(moved) < wait && !done() {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			now := run.NowMs()
			if now > last {
				gone += time.Duration(now-last) * time.Millisecond
				moved = time.Now()
			}
			last = now
		}
	}()
	return ctx, cancel
}
