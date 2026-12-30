package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// ErrClosedDuringAttach is what an attach says about a node it started, or was
// about to start, for an engine that has since been closed.
//
// Reported rather than absorbed, and reported as a failure: the caller asked
// for firmware on a network that no longer exists, and answering "started"
// would have the session counting nodes it does not own.
var ErrClosedDuringAttach = errors.New("the engine closed while its firmware was starting")

// isClosed says whether Close has already run.
func (e *Engine) isClosed() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.closed
}

// untilClosed is ctx, ended as well by this engine closing. For the waits of a
// start only: a process is started on the caller's own context, which its
// whole life hangs from.
func (e *Engine) untilClosed(ctx context.Context) (context.Context, context.CancelFunc) {
	c, stop := context.WithCancel(ctx)
	go func() {
		select {
		case <-e.closing:
			stop()
		case <-c.Done():
		}
	}()
	return c, stop
}

// whyNotStarted is a start's own error, or that the engine closed under it.
func (e *Engine) whyNotStarted(err error) error {
	if e.isClosed() {
		return ErrClosedDuringAttach
	}
	return err
}

// attachBudget is how long a firmware process gets to connect back, scaled by
// how many are being brought up at once.
//
// The connect itself is a socket handshake - milliseconds when a node has a
// core to itself. But up to workers processes start together, and each one
// brings MeshCore's loop, RadioLib and a virtual chip up before it answers; on
// a busy machine the last of a full dozen is scheduled late enough to miss a
// flat ten seconds, which is a loaded runner rather than a hung node. So the
// budget grows with the contention, for the same reason bootAdvanceTimeout
// does. Generous on purpose: this deadline exists to turn a process that will
// never connect into an error, not to police startup latency.
func attachBudget(workers int) time.Duration {
	if d := time.Duration(workers) * 5 * time.Second; d > 30*time.Second {
		return d
	}
	return 30 * time.Second
}

// bootAdvanceTimeout is how long a node gets to simulate its boot offset.
//
// Proportional, because the work is: a node told to advance two minutes runs
// two minutes of firmware, radio driver and virtual chip. The floor keeps a
// zero offset from having no patience at all.
func bootAdvanceTimeout(offsetMs uint32) time.Duration {
	// Twenty times the simulated span, with a generous floor.
	//
	// The factor is not caution, it is measurement: a dozen nodes advance
	// concurrently, each running MeshCore's loop, its driver, RadioLib and a
	// virtual chip for every simulated millisecond, and together they run
	// several times slower than real time. A factor of two failed all 154 nodes
	// on a five-second offset.
	//
	// Generous on purpose. This deadline exists to turn a hang into an error,
	// not to police performance - if it ever fires, something is stuck.
	d := time.Duration(offsetMs) * time.Millisecond * 20
	if d < 60*time.Second {
		return 60 * time.Second
	}
	return d
}

// exiter is implemented by a backend that can say its process is gone before
// anything ever attached to it. Optional, the same way TeeConsole in
// firmware.Start is: the native backend has a real child process to ask
// about; the emulated backend has a virtual machine, and forcing it to
// answer a question about an exec.Cmd it does not have would be the wrong
// kind of coupling.
type exiter interface {
	// Exited closes once the process is gone, whatever took it.
	Exited() <-chan struct{}
	// ExitError describes how, once Exited has closed.
	ExitError() error
	// StderrTail is the last of what the process said on its way out.
	StderrTail() string
}

func waitAttached(ctx context.Context, n *firmware.Node, timeout time.Duration) error {
	ex, canExit := n.Backend.(exiter)
	var exited <-chan struct{}
	if canExit {
		exited = ex.Exited()
	}
	deadline := time.Now().Add(timeout)
	for !n.Bridge.Attached() {
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case <-exited:
			// The process left before the bridge ever heard from it, so
			// waiting out the rest of the budget would only be reporting a
			// timeout for a cause that is already known. The exit itself, and
			// whatever it said on the way out, is a better answer than a
			// deadline.
			return exitedBeforeAttaching(ex)
		default:
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("firmware started but never connected within %v", timeout)
		}
		time.Sleep(2 * time.Millisecond)
	}
	return nil
}

// exitedBeforeAttaching turns a backend's own account of its dead process
// into the error waitAttached returns.
func exitedBeforeAttaching(ex exiter) error {
	msg := "firmware exited before connecting"
	if err := ex.ExitError(); err != nil {
		msg = fmt.Sprintf("%s: %v", msg, err)
	}
	tail := strings.TrimSpace(ex.StderrTail())
	if tail != "" {
		msg = fmt.Sprintf("%s:\n%s", msg, tail)
	}
	// A node that died in the dynamic linker exits 1 having written nothing we
	// wrote, and fifty-six of them at once read as a firmware fault. Saying so
	// here costs one line and is the difference between a cause and a symptom.
	if why := firmware.WhyTheHostCannotRunIt(tail); why != "" {
		msg = fmt.Sprintf("%s\n%s", msg, why)
	}
	return errors.New(msg)
}

// bootOffsetMs is how far into its own life a node already is when the run
// starts.
//
// Splitmix64 over the run seed and the node index: deterministic, cheap, and
// well distributed for adjacent indices — a plain multiply leaves the low bits
// correlated, which would stagger nodes into a handful of groups rather than
// spreading them.
func bootOffsetMs(seed uint64, i int, spreadMs uint32) uint32 {
	if spreadMs == 0 {
		return 0
	}
	x := seed + uint64(i+1)*0x9E3779B97F4A7C15
	x ^= x >> 30
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 27
	x *= 0x94D049BB133111EB
	x ^= x >> 31
	return uint32(x % uint64(spreadMs))
}

// DefaultBootSpreadMs is the window boot offsets are drawn from.
//
// Two minutes - the repeater's own advert interval - was the right window when
// the radio was a stub: a node's boot offset costs nothing to simulate if
// nothing happens during it. With MeshCore's real driver over RadioLib over a
// virtual chip, every one of those milliseconds runs the firmware's loop and a
// pile of SPI, and 154 nodes drawing from a two-minute window took half an hour
// to attach.
//
// Eight seconds keeps what the stagger is for. The point was never the width of
// the window but that nodes do not all start their advert timers on the same
// millisecond, which eight seconds breaks just as thoroughly - and MeshCore
// jitters its adverts on top of this anyway.
const DefaultBootSpreadMs = 8_000
