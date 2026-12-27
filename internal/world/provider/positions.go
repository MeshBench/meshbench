package provider

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// maxPositionsFile bounds a file of positions, which is a few hundred bytes a
// place: anything past it is some other file.
const maxPositionsFile = 32 << 20

// ReadPositions reads a file of places - a spreadsheet saved as CSV, a KML or
// KMZ from a map, a GPX from a GPS - as nodes with nothing known but a name,
// a position, and what the file says beyond that.
func ReadPositions(path string) ([]NodeRecord, error) {
	b, err := readBounded(path)
	if err != nil {
		return nil, err
	}
	var out []NodeRecord
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".csv", ".tsv", ".txt":
		out, err = csvPositions(b)
	case ".kml":
		out, err = kmlPositions(b)
	case ".kmz":
		if b, err = kmlInside(b); err == nil {
			out, err = kmlPositions(b)
		}
	case ".gpx":
		out, err = gpxPositions(b)
	default:
		return nil, fmt.Errorf("%s is not a file of positions: it reads CSV, KML, KMZ and GPX", filepath.Base(path))
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s has no positions in it", filepath.Base(path))
	}
	for i := range out {
		r := &out[i]
		r.Source = "file"
		if r.HasPosition && (r.Lat < -90 || r.Lat > 90 || r.Lon < -180 || r.Lon > 180) {
			return nil, fmt.Errorf("%s: %s is at %v, %v, which is not on the Earth: latitude and longitude may be the wrong way round",
				filepath.Base(path), r.Name, r.Lat, r.Lon)
		}
	}
	return out, nil
}

func readBounded(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.IsDir() || st.Size() > maxPositionsFile {
		return nil, fmt.Errorf("%s is too large to be a file of positions", filepath.Base(path))
	}
	return os.ReadFile(path)
}

// columns are the headings each thing goes by.
var columns = map[string][]string{
	"name":   {"name", "node", "label", "title", "site", "id"},
	"lat":    {"lat", "latitude", "y"},
	"lon":    {"lon", "lng", "long", "longitude", "x"},
	"kind":   {"kind", "type", "role"},
	"height": {"height", "height_m", "height (m)", "mast", "agl"},
}

func csvPositions(b []byte) ([]NodeRecord, error) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	r := csv.NewReader(bytes.NewReader(b))
	r.FieldsPerRecord, r.TrimLeadingSpace, r.LazyQuotes = -1, true, true
	r.Comma = separator(b)
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	at := map[string]int{}
	for want, names := range columns {
		at[want] = slices.IndexFunc(rows[0], func(h string) bool {
			return slices.Contains(names, strings.ToLower(strings.TrimSpace(h)))
		})
	}
	if at["lat"] < 0 || at["lon"] < 0 {
		return nil, errors.New("it needs a first line naming the columns, with lat and lon among them, such as name,lat,lon,height")
	}
	var out []NodeRecord
	for i, row := range rows[1:] {
		cell := func(what string) string {
			if k := at[what]; k >= 0 && k < len(row) {
				return strings.TrimSpace(row[k])
			}
			return ""
		}
		n := NodeRecord{Name: cell("name"), Kind: cell("kind")}
		if n.Name == "" {
			n.Name = fmt.Sprintf("Place %d", i+1)
		}
		n.HeightAGLm, _ = strconv.ParseFloat(cell("height"), 64)
		lat, e1 := strconv.ParseFloat(cell("lat"), 64)
		lon, e2 := strconv.ParseFloat(cell("lon"), 64)
		switch {
		case cell("lat") == "" && cell("lon") == "":
			// Counted as having no position, as a feed's would be.
		case e1 != nil || e2 != nil:
			return nil, fmt.Errorf("line %d: %q, %q is not a latitude and longitude in degrees", i+2, cell("lat"), cell("lon"))
		default:
			n.HasPosition, n.Lat, n.Lon = true, lat, lon
		}
		out = append(out, n)
	}
	return out, nil
}

// separator is what the first line is split by: a spreadsheet in a country
// that writes 56,2 saves with semicolons.
func separator(b []byte) rune {
	first, _, _ := bytes.Cut(b, []byte("\n"))
	best, most := ',', bytes.Count(first, []byte(","))
	for _, c := range []rune{';', '\t'} {
		if n := bytes.Count(first, []byte(string(c))); n > most {
			best, most = c, n
		}
	}
	return best
}

// kmlPositions takes every placemark that is a point, however deep in folders
// it is. Lines and outlines are not places to stand a node.
func kmlPositions(b []byte) ([]NodeRecord, error) {
	var out []NodeRecord
	d := xml.NewDecoder(bytes.NewReader(b))
	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		s, ok := t.(xml.StartElement)
		if !ok || s.Name.Local != "Placemark" {
			continue
		}
		var p struct {
			Name string `xml:"name"`
			At   string `xml:"Point>coordinates"`
		}
		if err := d.DecodeElement(&p, &s); err != nil {
			return nil, err
		}
		parts := strings.Split(strings.TrimSpace(p.At), ",")
		if len(parts) < 2 {
			continue
		}
		lon, e1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		lat, e2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if e1 != nil || e2 != nil {
			return nil, fmt.Errorf("%q has no readable position", p.Name)
		}
		out = append(out, NodeRecord{Name: named(p.Name, len(out)), HasPosition: true, Lat: lat, Lon: lon})
	}
}

// kmlInside is the KML a KMZ holds.
func kmlInside(b []byte) ([]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	for _, f := range z.File {
		if strings.EqualFold(filepath.Ext(f.Name), ".kml") {
			r, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer func() { _ = r.Close() }()
			return io.ReadAll(io.LimitReader(r, maxPositionsFile))
		}
	}
	return nil, errors.New("there is no KML inside it")
}

// gpxPositions takes the waypoints. Their elevation is above the sea, not the
// height of a mast, so it is left out.
func gpxPositions(b []byte) ([]NodeRecord, error) {
	var g struct {
		Points []struct {
			Lat  float64 `xml:"lat,attr"`
			Lon  float64 `xml:"lon,attr"`
			Name string  `xml:"name"`
		} `xml:"wpt"`
	}
	if err := xml.Unmarshal(b, &g); err != nil {
		return nil, err
	}
	out := make([]NodeRecord, 0, len(g.Points))
	for _, p := range g.Points {
		out = append(out, NodeRecord{Name: named(p.Name, len(out)), HasPosition: true, Lat: p.Lat, Lon: p.Lon})
	}
	if len(out) == 0 {
		return nil, errors.New("it has no waypoints: a recorded track is not a set of places")
	}
	return out, nil
}

func named(name string, i int) string {
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	return fmt.Sprintf("Place %d", i+1)
}
