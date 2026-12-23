package experiment

import (
	"fmt"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/mesh/companion"
	"github.com/MeshBench/meshbench/internal/mesh/proto"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// burst is the messages one cell sends: each sender's first at the moment the
// experiment names, and more after it where the arm offers a load.
type burst struct {
	e       *experiment
	arm     session.ExpArm
	seed    uint64
	senders []string

	pending []pendingSend
	// fired is whether the moment has come, and atMs when it did.
	fired bool
	atMs  uint32
	// offered counts the messages handed to a sender, and before is what the
	// mesh had delivered when the first was: adverts, which are not theirs.
	offered, before int
}

type pendingSend struct {
	node string
	atMs uint32
	nth  int
}

// due sends whatever has come due.
//
// Fired at the same simulated instant in every arm, not at the same wall-clock
// moment: arms take different amounts of real time to boot, and firing on a
// timer compares different points of the run.
func (b *burst) due(eng *engine.Engine) error {
	if !b.fired && eng.NowMs() >= b.e.SendAtMs {
		b.fire(eng)
	}
	for i := 0; i < len(b.pending); i++ {
		p := b.pending[i]
		if eng.NowMs() < p.atMs {
			continue
		}
		en, ok := eng.NodeByName(p.node)
		if !ok || en.Firmware == nil {
			return fmt.Errorf("send at %s: its firmware is not running", p.node)
		}
		if err := en.Firmware.Bridge.Type(companion.Frame(
			proto.SendChannelText(0, time.Unix(0, 0), b.text(p.nth)))); err != nil {
			return fmt.Errorf("send at %s: %w", p.node, err)
		}
		b.offered++
		b.pending = append(b.pending[:i], b.pending[i+1:]...)
		i--
		if next := p.atMs + b.arm.EveryMs; b.arm.EveryMs > 0 && next < b.atMs+b.arm.ForMs {
			b.pending = append(b.pending, pendingSend{node: p.node, atMs: next, nth: p.nth + 1})
		}
	}
	return nil
}

func (b *burst) fire(eng *engine.Engine) {
	// Staggered across the burst when asked for. An arm may override the
	// experiment's own, because "does spreading them help" is a question about
	// the arms rather than about the run.
	spread := b.e.SpreadMs
	if b.arm.SpreadMs != nil {
		spread = uint32(*b.arm.SpreadMs)
	}
	now := eng.NowMs()
	for i, name := range b.senders {
		at := now
		if spread > 0 && len(b.senders) > 1 {
			at += uint32(i) * spread / uint32(len(b.senders)-1)
		}
		b.pending = append(b.pending, pendingSend{node: name, atMs: at})
	}
	b.fired, b.atMs, b.before = true, now, delivered(eng)
	b.e.stage(b.arm, b.seed, fmt.Sprintf("fired at %d ms", now))
}

// text is the nth message of the cell. Numbered where there are several: two
// alike are one packet to every node that hears them.
func (b *burst) text(nth int) string {
	t := b.e.cellText(b.arm, b.seed)
	if b.arm.EveryMs > 0 {
		t += fmt.Sprintf(" %03d", nth)
	}
	return t
}

func delivered(eng *engine.Engine) int {
	n := 0
	for _, v := range eng.Scoreboard() {
		n += v.UniqueDelivery
	}
	return n
}
