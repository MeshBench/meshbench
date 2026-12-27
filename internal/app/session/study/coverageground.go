package study

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// lastRaster is the coverage asked for most recently: what it was asked with
// and the box it covered, so the ground missing under it can be fetched and the
// same picture drawn again over it.
type lastRaster struct {
	verb  string
	asked any
	box   [4]float64
	made  bool
}

// newestRaster counts the rasters started, so one still being worked out when
// another was asked for does not land on top of it.
func newestRaster(s *session.Sim) *atomic.Int64 {
	return session.DomainState(s, "coverage-newest", func() *atomic.Int64 { return new(atomic.Int64) })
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
		again := *last
		return s.FetchGround(st, w, last.box, estimate, func(ctx context.Context) {
			drawAgain(ctx, st, again)
		})
	})
	// Asked for by whatever changes what every path costs, such as turning the
	// buildings on.
	st.HandleInternal("coverage.redraw", func(w *state.World, _ any) (any, error) {
		again := *lastRasterOf(s)
		if !again.made || w.Coverage == nil {
			return nil, nil
		}
		go drawAgain(context.Background(), st, again)
		return map[string]any{"drawing": again.verb}, nil
	})
}

// drawAgain asks the same question again, whichever verb it was asked with: a
// planning question answered with a map of reach is a different picture.
func drawAgain(ctx context.Context, st *state.Store, last lastRaster) {
	if _, err := st.Do(ctx, last.verb, last.asked); err != nil {
		_, _ = st.Do(ctx, "ui.said", "the coverage could not be drawn again: "+err.Error())
	}
}
