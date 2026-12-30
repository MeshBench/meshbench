package firmware

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
)

// Advance runs the attached node forward to simulation time atMs and waits for
// it to say it got there.
//
// The wait is the point. A node left to free-run uses wall-clock time, so the
// order in which two nodes' transmissions reach the channel depends on host
// scheduling — and the same seed stops producing the same result, which
// CLAUDE.md rules out. Lockstep costs a round trip per tick and buys back
// reproducibility.
//
// It is also what makes a native node *faster* than real time rather than
// merely as fast: with the clock supplied rather than observed, a node that has
// nothing to do consumes a tick in microseconds.
func (b *Bridge) Advance(ctx context.Context, atMs uint32) error {
	if err := b.BeginAdvance(atMs); err != nil {
		return err
	}
	return b.WaitAdvance(ctx, atMs)
}

// BeginAdvance sends the tick without waiting for the ack.
//
// Split from the wait so an engine with three hundred nodes can put every tick
// on the wire before it blocks on anyone: the nodes then all advance at once
// across every core the machine has, and a step costs the slowest node rather
// than the sum of all of them. Sequential ticking is where a large scenario's
// CPU actually went — three hundred serialised round trips per step, at twelve
// steps a frame.
func (b *Bridge) BeginAdvance(atMs uint32) error {
	b.tickAt.Store(atMs)
	var payload [4]byte
	binary.BigEndian.PutUint32(payload[:], atMs)
	if err := b.send(kindTick, payload[:]); err != nil {
		return fmt.Errorf("firmware: tick %s to %d ms: %w", b.node, atMs, err)
	}
	return nil
}

// WaitAdvance blocks until the node has caught up to the tick.
func (b *Bridge) WaitAdvance(ctx context.Context, atMs uint32) error {
	for {
		select {
		case got := <-b.acked:
			// A stale ack is a node that fell behind and caught up; a future one
			// is a node running its own clock, which breaks the determinism the
			// tick exists to provide.
			if got == atMs {
				return nil
			}
			if got > atMs {
				return fmt.Errorf("firmware: %s acked %d ms, ahead of the requested %d", b.node, got, atMs)
			}
		case <-b.done:
			// The node is gone. Without this the wait can only end at its
			// deadline, and a caller that passed context.Background() waits for
			// ever - which is exactly how a dead firmware process froze the
			// whole application, frame thread and control socket together.
			return fmt.Errorf("firmware: %s stopped before reaching %d ms: %w", b.node, atMs, ErrClosed)
		case <-ctx.Done():
			return fmt.Errorf("firmware: %s did not reach %d ms: %w", b.node, atMs, ctx.Err())
		}
	}
}

// TransmitFinished tells the node the waveform it started has ended on the air.
//
// The node must not work this out for itself. It can only *estimate* airtime —
// that is what the firmware's own getEstAirtimeFor() is for, and estimating is
// all the firmware does on real hardware too. How long the transmission
// actually occupied the channel is a property of the samples the engine
// generated, and the engine is the only thing that knows it.
//
// Letting the node time its own transmission would quietly replace the
// simulation with the formula, which is the same class of mistake as deciding
// collisions with a rule instead of letting them emerge from the sum.
func (b *Bridge) TransmitFinished() error {
	if err := b.send(kindTxDone, nil); err != nil {
		return fmt.Errorf("firmware: signal end of transmission to %s: %w", b.node, err)
	}
	return nil
}

// Originate asks the firmware to send a message of its own.
//
// The distinction from Deliver matters. Deliver hands a node a frame that
// arrived on the air; Originate makes the node the author. A test that wants a
// flood has to use this, because a fabricated frame is not a MeshCore packet
// and every other node will drop it — correctly, and silently, which looks
// exactly like a network that does not relay.
func (b *Bridge) Originate(payload []byte) error {
	if err := b.send(kindOriginate, payload); err != nil {
		return fmt.Errorf("firmware: ask %s to originate: %w", b.node, err)
	}
	return nil
}

// SetChannel tells the node whether another station is on the air, and how much
// power there is in its channel, noise included.
//
// Sent immediately before the tick it applies to. Without it the node's radio
// reports the channel permanently clear - MeshCore's Radio base class answers
// isReceiving() with false - so listen-before-talk never defers and the whole
// CAD path is dead code. Two firmware builds differing only there then produce
// identical timing, which reads as "the change does nothing" rather than "the
// question was never asked".
func (b *Bridge) SetChannel(busy bool, levelDBm float64) error {
	payload := make([]byte, 3)
	if busy {
		payload[0] = 1
	}
	binary.BigEndian.PutUint16(payload[1:], quarterDB(levelDBm))
	if err := b.send(kindChannelBusy, payload); err != nil {
		return fmt.Errorf("firmware: channel state to %s: %w", b.node, err)
	}
	return nil
}

// CaughtUp reports, without waiting, whether the node has acknowledged the tick
// to atMs: for a node a debugger is holding, which the engine asks each tick
// rather than waits on. A node that has gone counts as caught up: held, it
// would never be ticked again and so never be noticed as down.
func (b *Bridge) CaughtUp(atMs uint32) bool {
	for {
		select {
		case <-b.done:
			return true
		case got := <-b.acked:
			if got >= atMs {
				return true
			}
		default:
			return false
		}
	}
}

// FrameStarted tells the node a frame's carrier begins here at atMs, its own
// clock, so its chip can land the frame as it arrives. The frame is still
// delivered, or not, when it ends. A node that has not said it takes the kind
// is told nothing, and receives each frame whole as before.
func (b *Bridge) FrameStarted(atMs uint32, frame []byte) error {
	b.mu.Lock()
	takes := b.takesFrameStarted
	b.mu.Unlock()
	if !takes {
		return nil
	}
	payload := binary.BigEndian.AppendUint32(make([]byte, 0, 4+len(frame)), atMs)
	if err := b.send(kindFrameStarted, append(payload, frame...)); err != nil {
		return fmt.Errorf("firmware: frame start to %s: %w", b.node, err)
	}
	return nil
}

// quarterDB is a level as the wire carries it, held to what the field can.
func quarterDB(v float64) uint16 {
	x := math.Round(v * 4)
	return uint16(int16(math.Max(math.MinInt16, math.Min(math.MaxInt16, x))))
}
