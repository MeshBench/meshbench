package session

import (
	"context"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/terrain"
)

// FetchGround downloads the elevation a box is missing, given as south, north,
// west and east, and runs landed once it is all there. An estimate says what it
// would cost and starts nothing.
func (s *Sim) FetchGround(st *state.Store, w *state.World, box [4]float64, estimate bool, landed func(context.Context)) (any, error) {
	return s.fetchGround(st, w, box, estimate, landed)
}

func (s *Sim) fetchGround(st *state.Store, w *state.World, box [4]float64, estimate bool, landed func(context.Context)) (any, error) {
	ts, ok := s.terrain().(*terrain.TileStore)
	if !ok || ts == nil {
		return nil, fmt.Errorf("no tile store on this machine")
	}
	// One gate, named where it is: a prefetch that silently granted its own
	// permission would be the way around the only question the application asks
	// before spending somebody's bandwidth.
	if ts.Offline && !estimate {
		return nil, fmt.Errorf(
			"terrain downloads are off on this machine; terrain.allow turns them on")
	}
	est := ts.Estimate(box[0], box[1], box[2], box[3])
	out := map[string]any{"tiles": est.Tiles, "to_fetch": est.ToFetch, "bytes_rough": est.BytesRough}
	if estimate {
		out["allowed"] = !ts.Offline
		return out, nil
	}
	if est.ToFetch == 0 {
		w.Say(fmt.Sprintf("all %d tiles for this area are already cached", est.Tiles))
		return map[string]any{"tiles": est.Tiles, "to_fetch": 0}, nil
	}
	if s.prefetching.Swap(true) {
		return nil, fmt.Errorf("a prefetch is already running")
	}
	w.Say(fmt.Sprintf("fetching %d of %d tiles, roughly %d MB",
		est.ToFetch, est.Tiles, est.BytesRough>>20))
	go s.fetchTiles(st, ts, box, est, landed)
	return out, nil
}

// fetchTiles is the download itself, as a job somebody can stop: a few thousand
// tiles is the longest thing an operator can start by accident.
func (s *Sim) fetchTiles(st *state.Store, ts *terrain.TileStore, box [4]float64, est terrain.Estimate, landed func(context.Context)) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	_, _ = st.Do(ctx, "job.progress", state.Job{
		ID: "tiles", What: terrainWords(0, est.BytesRough), Total: est.ToFetch, Cancel: stop})
	start := ts.FetchedBytes()
	ts.OnProgress = func(done, total int) {
		if done == 1 || done%16 == 0 || done == total {
			_, _ = st.Do(ctx, "job.progress", state.Job{
				ID: "tiles", What: terrainWords(ts.FetchedBytes()-start, est.BytesRough), Done: done, Total: total})
		}
	}
	err := ts.Prefetch(ctx, box[0], box[1], box[2], box[3])
	ts.OnProgress = nil
	// Over before anything is told so: what has landed is measured again, and
	// that fetches the squares under the links the box did not reach. It leaves
	// them alone while a download is running, and they stayed missing.
	s.prefetching.Store(false)
	// Outliving the cancel on purpose: the stop is the moment the operator most
	// needs to be told what happened.
	done, release := finishing(ctx)
	defer release()
	_, _ = st.Do(done, "job.done", "tiles")
	switch {
	case ctx.Err() != nil:
		// A cancel is not a failure, and saying so as one would teach an
		// operator to distrust the button they just pressed.
		_, _ = st.Do(done, "ui.said", "the tile fetch was stopped; what had already arrived is cached")
	case err != nil:
		_, _ = st.Do(done, "ui.said", "the tile fetch stopped: "+err.Error())
	default:
		_, _ = st.Do(done, "ui.said", fmt.Sprintf("the ground under this study is cached: %d tiles", est.Tiles))
		if landed != nil {
			landed(done)
		}
	}
}
