package experiment

import (
	"fmt"
	"math"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// deliveredMatrix is the experiment as arms against seeds, delivered per
// cell, for the heatmap that answers whether a difference between arms
// survived reseeding. Only the load sweep published a matrix, so an
// experiment's own result table had no heatmap under it. A cell not run, or
// one that failed, is NaN: not run and measured nothing are different claims.
// Called with e.mu held.
func (e *experiment) deliveredMatrix() *state.Matrix {
	arms := e.armLabels()
	m := &state.Matrix{Metric: "delivered", Arms: arms, Seeds: append([]uint64(nil), e.Seeds...)}
	m.Values = make([]float64, len(arms)*len(e.Seeds))
	for i := range m.Values {
		m.Values[i] = math.NaN()
	}
	row := map[string]int{}
	for i, a := range arms {
		row[a] = i
	}
	col := map[uint64]int{}
	for j, sd := range e.Seeds {
		col[sd] = j
	}
	for _, r := range e.results {
		i, okA := row[r.Arm]
		j, okS := col[r.Seed]
		if okA && okS && r.Err == "" {
			m.Values[i*len(e.Seeds)+j] = float64(r.Delivered)
		}
	}
	m.BySeed = bySeed(m)
	return m
}

// bySeed compares the first two arms seed by seed. A difference that holds on
// every one of three seeds or more, or on all but one of six or more, is
// unlikely to be the draw; two of three is what a coin does half the time.
func bySeed(m *state.Matrix) string {
	n := len(m.Seeds)
	if len(m.Arms) < 2 || n < 2 {
		return ""
	}
	more, fewer, runs, diff := 0, 0, 0, 0.0
	for s := range n {
		a, b := m.Values[s], m.Values[n+s]
		if math.IsNaN(a) || math.IsNaN(b) {
			continue
		}
		runs++
		diff += b - a
		if b > a {
			more++
		} else if b < a {
			fewer++
		}
	}
	if runs == 0 {
		return ""
	}
	if more == 0 && fewer == 0 {
		return fmt.Sprintf("%s and %s have the same %s on every seed.", m.Arms[0], m.Arms[1], m.Metric)
	}
	who, on := m.Arms[1], more
	if fewer > more || fewer == more && diff < 0 {
		who, on = m.Arms[0], fewer
	}
	what := "could be the seed"
	if steady(m.Values[:n]) && steady(m.Values[n:2*n]) {
		// The seeds changed nothing, so agreeing across them is one
		// comparison repeated and not several.
		return fmt.Sprintf("%s has more %s, by %.2f, and changing the seed changes nothing: this is one comparison, not %d.",
			who, m.Metric, math.Abs(diff/float64(runs)), runs)
	}
	if holds(on, runs) {
		what = "likely real"
	}
	return fmt.Sprintf("%s has more %s on %d of %d seeds, by %.2f on average: %s.",
		who, m.Metric, on, runs, math.Abs(diff/float64(runs)), what)
}

// holds is whether a difference seen on that many of the seeds is unlikely to
// be the draw.
func holds(on, runs int) bool {
	return on == runs && runs >= 3 || on == runs-1 && runs >= 6
}

// steady reports whether every cell that ran gave the same number.
func steady(cells []float64) bool {
	first := math.NaN()
	for _, v := range cells {
		if math.IsNaN(v) {
			continue
		}
		if !math.IsNaN(first) && v != first {
			return false
		}
		first = v
	}
	return true
}
