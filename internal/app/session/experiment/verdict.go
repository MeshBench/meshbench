package experiment

import (
	"fmt"
	"math"
)

// deliveries is the figure an experiment is run for: how many nodes a message
// reached. Where the arms really differ on it, that is the answer.
const deliveries = "unique deliveries"

// compared is every figure two arms are judged on, each with how one run reads.
var compared = []struct {
	said string
	of   func(Result) float64
}{
	{"receptions", func(r Result) float64 { return float64(r.RX) }},
	{"transmissions", func(r Result) float64 { return float64(r.TX) }},
	{"collisions", func(r Result) float64 { return float64(r.Collided) }},
	{"airtime", func(r Result) float64 { return r.AirtimeMs }},
	{deliveries, func(r Result) float64 { return float64(r.Delivered) }},
	{"redundant relays", func(r Result) float64 { return float64(r.Redundant) }},
}

// change is how one arm differs from the first on one figure.
type change struct {
	arm, base, what string
	by              float64 // a fraction of the first arm's mean
	// beyondSeeds is whether every run of one arm lies past every run of the
	// other, or it holds seed by seed. The arms share their seeds, so a pair of
	// runs is one draw under two settings, and a gap that opens on seven draws
	// of eight is real however widely the draws themselves range. Each figure is held to its own runs: a change in relays measured
	// against how much receptions vary said luck and result at once.
	beyondSeeds bool
	oneRun      bool
}

// largestChange is the difference from the first arm worth telling somebody: in
// deliveries, where the seeds do not explain it, then the biggest in any other
// figure they do not explain, or the biggest of all where they explain every
// one. Relays went first on size alone, and a setting that got the message to
// a third more of the mesh was reported as a rise in redundant ones. Not ok when
// fewer than two arms measured anything; an empty figure when all agree.
func (e *experiment) largestChange() (change, bool) {
	var ran []string
	runs := map[string][]Result{}
	for _, s := range e.summarise() {
		// An arm nothing measured has no numbers to compare, and its absent
		// ones would read as a fall of everything to zero.
		if n, _ := s["runs"].(int); n > 0 {
			name, _ := s["arm"].(string)
			ran = append(ran, name)
		}
	}
	if len(ran) < 2 {
		return change{}, false
	}
	for _, r := range e.results {
		if r.Err == "" {
			runs[r.Arm] = append(runs[r.Arm], r)
		}
	}
	best := change{base: ran[0]}
	for _, arm := range ran[1:] {
		for _, m := range compared {
			c, ok := changeIn(runs[ran[0]], runs[arm], m.of)
			if !ok {
				continue
			}
			c.arm, c.base, c.what = arm, ran[0], m.said
			if c.outranks(best) {
				best = c
			}
		}
	}
	return best, true
}

// outranks is whether this difference is the one to tell rather than b.
func (c change) outranks(b change) bool {
	if c.beyondSeeds != b.beyondSeeds {
		return c.beyondSeeds
	}
	if c.beyondSeeds && (c.what == deliveries) != (b.what == deliveries) {
		return c.what == deliveries
	}
	return math.Abs(c.by) > math.Abs(b.by)
}

// changeIn compares one figure over two arms' runs. Not ok where the first arm
// has none of it, which leaves nothing to be a fraction of, or where the means
// are as good as equal.
func changeIn(base, arm []Result, of func(Result) float64) (change, bool) {
	bLo, bHi, bMean := rangeOf(base, of)
	aLo, aHi, aMean := rangeOf(arm, of)
	if bMean == 0 {
		return change{}, false
	}
	by := (aMean - bMean) / bMean
	if math.Abs(by) < 0.005 {
		return change{}, false
	}
	oneRun := len(base) < 2 || len(arm) < 2
	return change{by: by, oneRun: oneRun, beyondSeeds: !oneRun && (aLo > bHi || aHi < bLo || holdsBySeed(base, arm, of))}, true
}

// holdsBySeed is whether one arm has more of a figure than the other on nearly
// every seed both ran.
func holdsBySeed(base, arm []Result, of func(Result) float64) bool {
	was := map[uint64]float64{}
	for _, r := range base {
		was[r.Seed] = of(r)
	}
	more, fewer, both := 0, 0, 0
	for _, r := range arm {
		v, ok := was[r.Seed]
		if !ok {
			continue
		}
		both++
		if of(r) > v {
			more++
		} else if of(r) < v {
			fewer++
		}
	}
	return holds(max(more, fewer), both)
}

func rangeOf(rs []Result, of func(Result) float64) (lo, hi, mean float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for _, r := range rs {
		v := of(r)
		lo, hi, mean = math.Min(lo, v), math.Max(hi, v), mean+v/float64(len(rs))
	}
	return lo, hi, mean
}

// verdict is what the sweep found, in one line, once it has finished.
//
// It exists because a table of numbers is not an answer, and because the
// answer is usually "nothing changed" - which somebody reading six columns of
// small percentages will not conclude on their own, and will instead read as a
// small change.
func (e *experiment) verdict() string {
	c, ok := e.largestChange()
	switch {
	case !ok:
		return ""
	case c.what == "":
		return "No difference. Every arm produced the same numbers."
	case c.oneRun:
		return fmt.Sprintf("The largest change, %s on %s by %+.1f%% against %s, comes from one run, "+
			"so it could be the seed.", c.what, c.arm, c.by*100, c.base)
	case !c.beyondSeeds:
		return fmt.Sprintf("No difference worth reporting: the largest change, %s on %s by %+.1f%% "+
			"against %s, is one the seeds make on their own.", c.what, c.arm, c.by*100, c.base)
	}
	return fmt.Sprintf("%s changed %s by %+.1f%% against %s, more than the seeds do on their own.",
		c.arm, c.what, c.by*100, c.base)
}
