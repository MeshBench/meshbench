package main

import (
	"bytes"
	"encoding/base64"
	"image/png"
)

// Raster is a coverage or shade image ready for the map: a PNG and the box
// it covers. Sent on request rather than in every view, because a raster is
// megabytes and the view goes out eight times a second.
type Raster struct {
	Node   string  `json:"node"`
	URL    string  `json:"url"`
	South  float64 `json:"south"`
	North  float64 `json:"north"`
	West   float64 `json:"west"`
	East   float64 `json:"east"`
	NoData int     `json:"noData"`
	Cells  int     `json:"cells"`
}

// Coverage is the raster last computed, or an empty one.
func (b *Bridge) Coverage() Raster {
	s := b.st.Snapshot()
	if s == nil || s.Coverage == nil || s.Coverage.Image == nil {
		return Raster{}
	}
	c := s.Coverage
	var buf bytes.Buffer
	if err := png.Encode(&buf, c.Image); err != nil {
		return Raster{}
	}
	return Raster{Node: c.Node, URL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
		South: c.South, North: c.North, West: c.West, East: c.East, NoData: c.NoDataCells, Cells: c.Cells}
}
