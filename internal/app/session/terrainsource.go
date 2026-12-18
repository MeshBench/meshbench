package session

import (
	"github.com/MeshBench/meshbench/internal/rf/propagation"
	"github.com/MeshBench/meshbench/internal/rf/terrain"
)

// terrainStore is the elevation the engine sees.
//
// The same on-disk cache the rest of the tool fills, and offline: a path loss
// computed while a tile downloads is a path loss nobody asked for at a moment
// nobody chose. Missing tiles answer "no data", which the engine already
// handles - it is bare earth for that profile and says so.
// terrainCached is terrain that answers only from the tile cache - for the
// callers that must not block on a download, where a missing tile is an
// honest gap rather than a wait.
func (s *Sim) terrainCached() propagation.Terrain {
	t := s.terrain()
	if ts, ok := t.(*terrain.TileStore); ok {
		return cachedOnly{ts}
	}
	return t
}

type cachedOnly struct{ ts *terrain.TileStore }

func (c cachedOnly) ElevationM(lat, lon float64) (float64, bool) {
	return c.ts.ElevationCachedM(lat, lon)
}

func (s *Sim) terrain() propagation.Terrain {
	if s.terr != nil {
		return s.terr
	}
	dir := s.tileCacheDir()
	if dir == "" {
		s.terr = bareEarth{}
		return s.terr
	}
	st, err := terrain.NewTileStore(dir)
	if err != nil {
		s.terr = bareEarth{}
		return s.terr
	}
	st.Zoom = terrain.DefaultZoom
	if s.tileCacheTiles > 0 {
		st.MaxLoadedTiles = s.tileCacheTiles
	}
	// Off until somebody says otherwise. The lazy fetch inside a profile walk
	// is the path that spent half a gigabyte unasked, and gating only the
	// announced prefetch would have left it doing exactly that, one tile at a
	// time, from the middle of a measurement.
	st.Offline = !s.terrainAllowed()
	s.terr = st
	return s.terr
}

// bareEarth answers for nowhere, which is not the same as answering zero: the
// engine treats "no data" as a profile it cannot use rather than as sea level
// across the Atlantic.
type bareEarth struct{}

func (bareEarth) ElevationM(float64, float64) (float64, bool) { return 0, false }
