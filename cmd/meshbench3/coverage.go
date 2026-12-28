package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"math"
)

// Raster is a coverage or shade image ready for the map: a PNG and the box
// it covers. Sent on request rather than in every view, because a raster is
// megabytes and the view goes out eight times a second.
type Raster struct {
	Node  string `json:"node"`
	Title string `json:"title"`
	// Key is what each colour means.
	Key    []RasterKey `json:"key"`
	URL    string      `json:"url"`
	South  float64     `json:"south"`
	North  float64     `json:"north"`
	West   float64     `json:"west"`
	East   float64     `json:"east"`
	NoData int         `json:"noData"`
	Cells  int         `json:"cells"`
	// SquareM is how wide one square of the picture is on the ground.
	SquareM int `json:"squareM"`
}

// RasterKey is one colour of a raster, as CSS has it, and what it says.
type RasterKey struct {
	Colour string `json:"colour"`
	Says   string `json:"says"`
}

// Coverage is the raster last computed, or an empty one.
func (b *Bridge) Coverage() Raster {
	s := b.snap()
	if s == nil || s.Coverage == nil || s.Coverage.Image == nil {
		return Raster{}
	}
	c := s.Coverage
	var buf bytes.Buffer
	if err := png.Encode(&buf, c.Image); err != nil {
		return Raster{}
	}
	key := make([]RasterKey, 0, len(c.Key))
	for _, k := range c.Key {
		key = append(key, RasterKey{Colour: fmt.Sprintf("rgb(%d %d %d)", k.Colour.R, k.Colour.G, k.Colour.B), Says: k.Says})
	}
	return Raster{Key: key, Node: c.Node, Title: c.Title, URL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
		South: c.South, North: c.North, West: c.West, East: c.East, NoData: c.NoDataCells, Cells: c.Cells,
		SquareM: int(math.Round((c.North - c.South) * 111320 / float64(max(1, c.Image.Bounds().Dy()))))}
}
