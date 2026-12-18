package state

import (
	"context"
	"fmt"
)

// Outside is a verb that answers without the world: it forwards to something
// else - another session, a window - and waits for that. Run on the store's
// goroutine, the wait stopped the whole store with it: the run's clock, the
// window's view and every other caller, for as long as the far end took.
type Outside func(ctx context.Context, params any) (any, error)

// HandleOutside registers a verb that Do runs on the caller's goroutine. It is
// listed and claimed like any other, so the socket offers it and a second
// registration under the name still panics; it must not touch the world.
func (s *Store) HandleOutside(verb string, h Outside) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.claim(verb)
	if s.outside == nil {
		s.outside = map[string]Outside{}
	}
	s.outside[verb] = h
	s.handlers[verb] = func(*World, any) (any, error) {
		return nil, fmt.Errorf("%s answers off the store and was reached on it", verb)
	}
}

// outsideHandler is the off-store handler for verb, or nil.
func (s *Store) outsideHandler(verb string) Outside {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.outside[verb]
}
