package study

import (
	"context"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// lastRaster is the coverage asked for most recently: what it was asked with
// and the box it covered, so the ground missing under it can be fetched and the
// same picture drawn again over it.
type lastRaster struct {
	asked any
	box   [4]float64
	made  bool
}

func lastRasterOf(s *session.Sim) *lastRaster {
	return session.DomainState(s, "coverage-last", func() *lastRaster { return &lastRaster{} })
}

// registerCoverageGround is the way out of a raster drawn over missing hills.
// The links' own ground is fetched before they are measured, and a raster
// covers far more than the lines between nodes, so it had none of its own.
func registerCoverageGround(st *state.Store, s *session.Sim) {
	st.Handle("coverage.fetch_ground", func(w *state.World, p any) (any, error) {
		last := lastRasterOf(s)
		if !last.made {
			return nil, fmt.Errorf("no coverage has been drawn yet, so there is no ground to fetch under it")
		}
		mp, _ := p.(map[string]any)
		estimate, _ := mp["estimate"].(bool)
		asked := last.asked
		return s.FetchGround(st, w, last.box, estimate, func(ctx context.Context) {
			if _, err := st.Do(ctx, "coverage.map", asked); err != nil {
				_, _ = st.Do(ctx, "ui.said", "the ground is here, and the coverage could not be drawn again: "+err.Error())
			}
		})
	})
}
