package experiment

import (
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
	return m
}
