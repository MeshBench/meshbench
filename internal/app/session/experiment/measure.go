package experiment

import (
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// contentionClasses is what an arm counts as a collision: the miss classes
// where traffic lost to traffic rather than to distance. A quiet miss is not
// one of them, and neither is a node deafened by its own transmitter, which
// is timing rather than contention.
var contentionClasses = map[engine.Class]bool{
	engine.ClassInterference: true,
	engine.ClassCollision:    true,
	engine.ClassReceiverBusy: true,
}

// measure reads what one cell did off its engine: the totals, and what the
// ledger holds from baseline on.
func (e *experiment) measure(eng *engine.Engine, out *Result, baseline int, sends *burst, chipBefore map[string]firmware.RadioStats) {
	out.DutyPct = map[string]float64{}
	for _, v := range eng.Scoreboard() {
		out.DutyPct[v.Name] = v.DutyCyclePct
		out.TX += v.Sent
		out.RX += v.Heard
		out.Delivered += v.UniqueDelivery
		out.Redundant += v.RedundantRelay
		out.AirtimeMs += float64(v.AirtimeMs)
	}

	out.FromBurst = out.Delivered - sends.before

	// Collisions, and the shape of the flood, both off the ledger.
	//
	// Collisions had nothing counting them at all: the scoreboard has no field
	// for them, so Collided stayed zero however hard the arms collided, and a
	// zero that is never written looks exactly like a channel nobody contended
	// for. It is a miss that would have decoded on its own and did not, which
	// is the engine's own account of capture rather than a rule on top of it.
	//
	// All three contention causes, off the class rather than off the detail
	// sentence: a packet beaten by a louder one, one whose symbols a collision
	// destroyed, and one that arrived at a demodulator already following
	// somebody else are all traffic losing to traffic, and matching a phrase
	// counted only the first of them.
	//
	// PerSecond is receptions per second after the burst. A total says which
	// arm delivered more; the shape says whether it did so in one clean wave or
	// in a long tail of retries, and those are different networks.
	if e.RunForMs > sends.atMs {
		secs := int((e.RunForMs-sends.atMs)/1000) + 1
		out.PerSecond = make([]int, secs)
	}
	for _, ev := range eng.Events()[min(baseline, len(eng.Events())):] {
		switch {
		case ev.Kind == "miss" && contentionClasses[engine.EventClass(ev)]:
			out.Collided++
		case ev.Kind == "rx" && sends.fired && ev.AtMs >= sends.atMs:
			if b := int((ev.AtMs - sends.atMs) / 1000); b >= 0 && b < len(out.PerSecond) {
				out.PerSecond[b]++
			}
		}
	}

	// What this cell's deliveries were worth in decibels. Read from the engine
	// rather than derived from the rows above, because a total cannot say how
	// close any of it came.
	sens := eng.Sensitivity()
	out.AtRisk = make([]float64, len(engine.MarginEdgesDB))
	for i := range engine.MarginEdgesDB {
		out.AtRisk[i] = sens.AtRisk(i)
	}
	out.Chip = chipStats(eng, chipBefore)
}
