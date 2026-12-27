package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/fixture"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// schedule is a fixture's traffic, played against simulated time.
//
// Shared by test, which runs it to a fixed end, and serve, which runs it for as
// long as a client stays: a served mesh with the schedule left out is a quiet
// mesh, and a client tested against a quiet mesh has been told nothing about
// the busy one the fixture describes.
type schedule struct {
	queue []scheduled
	quiet bool
}

// mesh is what a schedule is played against: a clock that runs, and nodes that
// can be typed at.
type mesh interface {
	NowMs() uint32
	Run(ctx context.Context, untilMs uint32) error
	say(node, line string, nowMs uint32) error
}

// running is an engine with firmware up.
type running struct{ *engine.Engine }

func (r running) say(node, line string, nowMs uint32) error {
	n, ok := r.NodeByName(node)
	if !ok || n.Firmware == nil {
		return errors.New("it runs no firmware")
	}
	return say(n, line, nowMs)
}

type scheduled struct {
	fixture.Send
	next uint32
	done bool
}

func newSchedule(sends []fixture.Send, quiet bool) *schedule {
	s := &schedule{quiet: quiet}
	for _, snd := range sends {
		s.queue = append(s.queue, scheduled{Send: snd, next: snd.AtMs, done: snd.Command == ""})
	}
	return s
}

// nextDue is the earliest time after now that something is due, or limit if
// nothing is due before it.
func (s *schedule) nextDue(now, limit uint32) uint32 {
	until := limit
	for i := range s.queue {
		q := &s.queue[i]
		if !q.done && q.next > now && q.next < until {
			until = q.next
		}
	}
	return until
}

// fire types every line that is due at or before now.
func (s *schedule) fire(e mesh, now uint32) error {
	for i := range s.queue {
		q := &s.queue[i]
		if q.done || q.next > now {
			continue
		}
		if err := e.say(q.Node, q.Command, now); err != nil {
			return fmt.Errorf("send at %d ms: %s: %w", q.AtMs, q.Node, err)
		}
		if !s.quiet {
			fmt.Printf("  %6.1f s  %s: %s\n", float64(now)/1000, q.Node, q.Command)
		}
		if q.EveryMs > 0 {
			q.next = now + q.EveryMs
		} else {
			q.done = true
		}
	}
	return nil
}
