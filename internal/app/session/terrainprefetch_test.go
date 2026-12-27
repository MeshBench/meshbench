package session

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/terrain"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// The warm prefetches the ground under its lines, never the box around its
// fleet: the rectangle around a coastal country is mostly open sea no profile
// crosses, and prefetching it fetched twenty-eight thousand tiles of Atlantic
// while the operator watched the warm sit on zero percent.
func TestProfileTilesIsLinesNotABox(t *testing.T) {
	// Two clusters far apart: the lines between them are a narrow diagonal
	// band, and the box around them is everything.
	var nodes []scenario.Node
	for i := 0; i < 4; i++ {
		n := scenario.Node{}
		n.Position.Lat, n.Position.Lon = 55.0+0.01*float64(i), -6.0
		nodes = append(nodes, n)
		m := scenario.Node{}
		m.Position.Lat, m.Position.Lon = 58.0, -2.0+0.01*float64(i)
		nodes = append(nodes, m)
	}
	tiles := profileTiles(context.Background(), nodes, terrain.DefaultZoom)
	boxCount, _, _, _, _ := terrain.TilesForBounds(55.0, 58.0, -6.0, -2.0, terrain.DefaultZoom)
	if len(tiles) == 0 {
		t.Fatal("no tiles at all")
	}
	if len(tiles) >= boxCount/2 {
		t.Fatalf("the line set holds %d tiles against the box's %d; that is a "+
			"box wearing a different name", len(tiles), boxCount)
	}
}

// A country-sized fleet's tile set must be computable in moments: it runs at
// the head of every cold warm, and a pre-pass that costs minutes is the very
// stall it exists to prevent.
func TestProfileTilesIsQuickAtCountryScale(t *testing.T) {
	if testing.Short() {
		t.Skip("timing test")
	}
	var nodes []scenario.Node
	for i := 0; i < 450; i++ {
		n := scenario.Node{}
		n.Position.Lat = 51.5 + 7.0*float64(i%21)/21
		n.Position.Lon = -10.0 + 11.0*float64(i%23)/23
		nodes = append(nodes, n)
	}
	start := time.Now()
	tiles := profileTiles(context.Background(), nodes, terrain.DefaultZoom)
	took := time.Since(start)
	if took > 15*time.Second {
		t.Fatalf("computing %d tiles for 450 nodes took %v; the pre-pass has "+
			"become the stall", len(tiles), took)
	}
	t.Logf("450 nodes: %d tiles in %v", len(tiles), took)
}

// flatTiles answers every tile asked for with level ground.
type flatTiles struct{ body []byte }

func (f flatTiles) Do(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Status: "OK", Body: io.NopCloser(bytes.NewReader(f.body))}, nil
}

// The hills arrived and the network went on saying it stood on bare earth,
// with the links it had measured there.
func TestTheLinksAreMeasuredOverHillsJustDownloaded(t *testing.T) {
	st, s := aNetwork(t)
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{R: 128, A: 255}), image.Point{}, draw.Src)
	var tile bytes.Buffer
	if err := png.Encode(&tile, img); err != nil {
		t.Fatal(err)
	}
	ts, err := terrain.NewTileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ts.Zoom, ts.HTTP, ts.Offline = terrain.DefaultZoom, flatTiles{tile.Bytes()}, true
	s.gpuAsked, s.terr = true, ts
	s.build(s.nodes, 869.618)
	t.Cleanup(func() { _ = s.eng.Close() })
	s.warm(st, 2)
	waitWarmed(t, s, "measured with no ground")
	if g := st.Snapshot().Ground.State; g == state.GroundTerrain {
		t.Fatalf("with no tiles the ground is %q", g)
	}
	ts.Offline = false
	if _, err := st.Do(t.Context(), "terrain.prefetch", nil); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(30 * time.Second); st.Snapshot().Ground.State != state.GroundTerrain; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the hills are here and the ground is still %q", st.Snapshot().Ground.State)
		}
	}
}
