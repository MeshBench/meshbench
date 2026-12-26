package study

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/environ"
	"github.com/MeshBench/meshbench/internal/rf/propagation"
	"github.com/MeshBench/meshbench/internal/study/coverage"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// coverageJob is one network-wide study as it was asked for. It holds the
// nodes and what they are priced over rather than asking the session for them,
// because it runs beside the session for minutes and the network can change
// under it.
type coverageJob struct {
	mode                     string
	nodes                    []scenario.Node
	env                      environ.Provider
	ground, cached           propagation.Terrain
	excessLossDB             float64
	south, north, west, east float64
	w, h                     int
	network                  int
}

// runCoverage rasters every node over the one box and hands back the lot.
//
// Stopping it is study's to end: the job says so and draws nothing.
func runCoverage(study context.Context, st *state.Store, j coverageJob) {
	ctx := context.WithoutCancel(study) // a stopped study still has to say so
	id, total := "coverage-"+j.mode, len(j.nodes)*j.h
	var rows atomic.Int64
	rowDone := func() {
		if n := int(rows.Add(1)); n%16 == 0 && study.Err() == nil {
			_, _ = st.Do(ctx, "job.progress", state.Job{ID: id, What: "coverage: " + j.mode, Done: n, Total: total})
		}
	}
	// One index over every building the rays could cross, for the job.
	var built *environ.PathIndex
	if j.env != nil {
		built = environ.NewPathIndex(j.env, j.cached, j.south-0.05, j.west-0.05, j.north+0.05, j.east+0.05)
	}
	rasters := make([]*coverage.Raster, 0, len(j.nodes))
	var names []string // of the rasters, in their order
	var last error
	for i := range j.nodes {
		r, err := rasterOnBox(study, rowDone, j.ground, j.excessLossDB, j.nodes[i], j.south, j.north, j.west, j.east, j.w, j.h, built)
		if study.Err() != nil {
			_, _ = st.Do(ctx, "job.done", id)
			_, _ = st.Do(ctx, "ui.said", "the coverage study was stopped, so nothing was drawn")
			return
		}
		if err != nil {
			last = err
		} else if r != nil {
			rasters, names = append(rasters, r), append(names, j.nodes[i].Name)
		}
	}
	combined, err := coverage.Combine(rasters)
	if len(rasters) == 0 && last != nil {
		err = fmt.Errorf("no node's coverage could be worked out: %w", last)
	}
	if err != nil {
		// The bar ends with the reason in it: one left running reads as a
		// study still at work.
		_, _ = st.Do(ctx, "job.progress", state.Job{ID: id,
			What: "coverage failed: " + err.Error(), Done: 1, Total: 1, Finished: true, Failed: true})
		return
	}
	_, _ = st.Do(ctx, "coverage.set", paintAnswer(combined, j.mode, j.network, names))
	_, _ = st.Do(ctx, "coverage.combined", map[string]any{"mode": j.mode, "combined": combined})
}
