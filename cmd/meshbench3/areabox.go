package main

import "github.com/MeshBench/meshbench/internal/app/state"

// areaBox is the box round every study area: west, south, east, north, or
// empty when there is none.
func areaBox(areas []state.Area) []float64 {
	var box []float64
	for _, a := range areas {
		for _, r := range a.Rings {
			for _, p := range r {
				if box == nil {
					box = []float64{p.Lon, p.Lat, p.Lon, p.Lat}
				}
				box[0], box[1] = min(box[0], p.Lon), min(box[1], p.Lat)
				box[2], box[3] = max(box[2], p.Lon), max(box[3], p.Lat)
			}
		}
	}
	return box
}

// areaLines is the outline of every study area, holes included, as the lines
// of a GeoJSON MultiLineString.
func areaLines(areas []state.Area) [][][2]float64 {
	lines := [][][2]float64{}
	for _, a := range areas {
		for _, rs := range [][][]state.Point{a.Rings, a.Holes} {
			for _, r := range rs {
				line := make([][2]float64, 0, len(r)+1)
				for _, p := range r {
					line = append(line, [2]float64{p.Lon, p.Lat})
				}
				if len(line) > 1 && line[0] != line[len(line)-1] {
					line = append(line, line[0])
				}
				lines = append(lines, line)
			}
		}
	}
	return lines
}
