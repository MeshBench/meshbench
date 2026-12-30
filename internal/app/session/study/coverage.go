// Coverage from one node, as a raster the map can draw.
//
// The computation is the same internal/coverage the planning tools use, with
// the same remote assumption - a person holding a handheld at 1.5 m - so a
// coverage picture here and a coverage answer there cannot disagree.
package study

import (
	"context"
	"image"
	"image/color"
	"sync"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/environ"
	"github.com/MeshBench/meshbench/internal/rf/propagation"
	"github.com/MeshBench/meshbench/internal/study/coverage"
	"github.com/MeshBench/meshbench/internal/study/linkbudget"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// rasterOnBox is one node's raster over a caller-chosen box and grid - the
// shape the network-wide questions need, because rasters can only be combined
// when every node answered over the same ground.
func rasterOnBox(ctx context.Context, rowDone func(), ground propagation.Terrain, excessLossDB float64, n scenario.Node,
	south, north, west, east float64, w, h int, built *environ.PathIndex) (*coverage.Raster, error) {
	r := &coverage.Raster{
		South: south, North: north, West: west, East: east,
		Width: w, Height: h,
		Cells:   make([]coverage.Cell, w*h),
		FreqMHz: freqOf(n),
	}
	fixed := coverage.Endpoint{
		Name: n.Name, Lat: n.Position.Lat, Lon: n.Position.Lon,
		HeightAGLm: n.HeightAGLm, TxPowerDBm: n.TxPowerDBm,
		SensitivityDBm:   linkbudget.SensitivityDBm(n),
		UncertaintyKm:    n.UncertaintyKm,
		GainTowardsDBi:   func(b, e float64) float64 { return n.Antenna.GainTowardsDBi(b, e) },
		RxGainTowardsDBi: rxGain(n),
	}
	// The remote is a person with a handheld at 1.5 m, which is the assumption
	// the planning tools make. Stated here so that changing it is a decision
	// rather than a discovery.
	opts := coverage.Options{
		RemoteHeightAGLm: 1.5, RemoteTxPowerDBm: 20, RemoteGainDBi: 0,
		RemoteSensitivityDBm: linkbudget.SensitivityDBm(n), ProfileStepM: 120,
		ExcessLossDB: excessLossDB, RowDone: rowDone,
	}
	if built != nil {
		pool := sync.Pool{New: func() any { return &environ.PathScratch{} }}
		opts.BuildingLossDB = func(lat, lon, txAslM, rxAslM, distM float64) float64 {
			sc := pool.Get().(*environ.PathScratch) //nolint:forcetypeassert // sync.Pool with a typed New
			defer pool.Put(sc)
			return built.PathLossDB(sc, fixed.Lat, fixed.Lon, txAslM, lat, lon, rxAslM, distM, r.FreqMHz)
		}
	}
	if err := coverage.Compute(ctx, fixed, ground, r, opts); err != nil {
		return nil, err
	}
	return r, nil
}

func freqOf(n scenario.Node) float64 {
	if n.Radio.CentreHz > 0 {
		return n.Radio.CentreHz / 1e6
	}
	return 869.618
}

// paintCoverage turns cells into pixels.
//
// Two-way first: a cell where the far end can be heard but cannot answer is
// drawn differently from one that works, because that asymmetry is the whole
// reason coverage is computed as a pair of margins rather than one.
func paintCoverage(r *coverage.Raster, name string) *state.Coverage {
	img := image.NewRGBA(image.Rect(0, 0, r.Width, r.Height))
	noData := 0
	for y := 0; y < r.Height; y++ {
		for x := 0; x < r.Width; x++ {
			c := r.At(x, y)
			var col color.NRGBA
			switch {
			case c.NoData:
				noData++
				// Left clear: ignorance is not a result.
			case c.Workable():
				// The pessimistic end of the band, so a node nobody has
				// surveyed does not paint the same green as a mast that has
				// been.
				col = rampFor(c.WorstCaseDB())
			case c.OneWay():
				col = overlay(coverage.OneWay)
			}
			img.Set(x, y, col) // Set, because the image holds its colours premultiplied
		}
	}
	return &state.Coverage{
		Node:  name,
		Image: img,
		South: r.South, North: r.North, West: r.West, East: r.East,
		NoDataCells: noData, Cells: r.Width * r.Height, Key: []state.CoverageKey{
			{Colour: rampFor(20), Says: "20 dB to spare, or more"},
			{Colour: rampFor(10), Says: "10 dB to spare"},
			{Colour: rampFor(0), Says: "Only just works"},
			{Colour: overlay(coverage.OneWay), Says: "Can hear it, cannot answer"},
		},
	}
}

// rampFor is the coverage overlay's colour, from the shared ramp so the
// picture and the legend beside it cannot drift.
func rampFor(marginDB float64) color.NRGBA {
	return overlay(coverage.Ramp(marginDB))
}

// overlay is a colour as it goes over the map.
func overlay(c color.RGBA) color.NRGBA {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 150}
}

// rxGain is the gain of the antenna a node listens on, or nil when it is the
// one it sends on.
func rxGain(n scenario.Node) func(bearingDeg, elevationDeg float64) float64 {
	if n.RxAntenna == nil {
		return nil
	}
	return n.RxAntenna.GainTowardsDBi
}
