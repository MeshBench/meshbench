package study

import (
	"context"
	"fmt"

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
}

// runCoverage rasters every node over the one box and hands back the lot.
func runCoverage(st *state.Store, j coverageJob) {
	ctx := context.Background()
	// One index over every building the rays could cross, for the job.
	var built *environ.PathIndex
	if j.env != nil {
		built = environ.NewPathIndex(j.env, j.cached, j.south-0.05, j.west-0.05, j.north+0.05, j.east+0.05)
	}
	rasters := make([]*coverage.Raster, 0, len(j.nodes))
	var last error
	for i := range j.nodes {
		r, err := rasterOnBox(j.ground, j.excessLossDB, j.nodes[i], j.south, j.north, j.west, j.east, j.w, j.h, built)
		if err != nil {
			last = err
		} else if r != nil {
			rasters = append(rasters, r)
		}
		if i%10 == 0 {
			_, _ = st.Do(ctx, "job.progress", state.Job{
				ID: "coverage-" + j.mode, What: "coverage: " + j.mode, Done: i, Total: len(j.nodes)})
		}
	}
	combined, err := coverage.Combine(rasters)
	if len(rasters) == 0 && last != nil {
		err = fmt.Errorf("no node's coverage could be worked out: %w", last)
	}
	if err != nil {
		// The bar ends with the reason in it: one left running reads as a
		// study still at work.
		_, _ = st.Do(ctx, "job.progress", state.Job{ID: "coverage-" + j.mode,
			What: "coverage failed: " + err.Error(), Done: 1, Total: 1, Finished: true, Failed: true})
		return
	}
	_, _ = st.Do(ctx, "coverage.combined", map[string]any{"mode": j.mode, "combined": combined})
}
