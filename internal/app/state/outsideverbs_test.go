package state

import (
	"context"
	"testing"
	"time"
)

// A verb that waits on something else does not stop the store: other verbs
// are answered while it waits.
func TestAnOutsideVerbDoesNotHoldTheStore(t *testing.T) {
	s := New(10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	release := make(chan struct{})
	s.HandleOutside("slow.forward", func(ctx context.Context, _ any) (any, error) {
		<-release
		return "done", nil
	})
	s.Handle("quick", func(*World, any) (any, error) { return "quick", nil })
	go s.Run(ctx)
	go func() { _, _ = s.Do(ctx, "slow.forward", nil) }()
	time.Sleep(20 * time.Millisecond)
	qctx, qcancel := context.WithTimeout(ctx, time.Second)
	defer qcancel()
	if got, err := s.Do(qctx, "quick", nil); err != nil || got != "quick" {
		t.Fatalf("while an outside verb waited: %v, %v", got, err)
	}
	close(release)
	found := false
	for _, v := range s.PublicVerbs() {
		found = found || v == "slow.forward"
	}
	if !found {
		t.Error("an outside verb is not offered")
	}
}
