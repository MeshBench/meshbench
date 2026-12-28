// The map's background, fetched once and kept.
//
// The page asks this for its map tiles rather than the sites that draw them.
// WebKit's own cache keeps a tile only as long as a site allows, and has
// nothing to offer when a site sends a tile that is not a picture.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg" // the satellite pictures
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/version"
)

const (
	tilesPath = "/maptiles/"
	// tileKeep is how old a kept tile may be before a newer one is asked for.
	// The old one still serves where the site cannot be reached.
	tileKeep = 30 * 24 * time.Hour
	tileSide = 256
	tileMax  = 4 << 20
)

// tileSite is one place tiles come from. halves says a tile it sends broken
// may be made from the four beneath it: true of a picture, and not of heights,
// which are numbers written as colours.
type tileSite struct {
	url    string
	halves bool
	deep   int
}

var tileSites = map[string]tileSite{
	"topo":    {"https://tile.opentopomap.org/{z}/{x}/{y}.png", true, 17},
	"sat":     {"https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}", true, 19},
	"heights": {"https://s3.amazonaws.com/elevation-tiles-prod/terrarium/{z}/{x}/{y}.png", false, 14},
}

var errNoTile = errors.New("the site has no such tile")

type mapTiles struct {
	dir    string
	sites  map[string]tileSite
	client *http.Client
}

// newMapTiles keeps tiles where Settings › Resources counts and removes them.
func newMapTiles() *mapTiles {
	m := &mapTiles{sites: tileSites, client: &http.Client{Timeout: 20 * time.Second}}
	if base, err := os.UserCacheDir(); err == nil {
		m.dir = filepath.Join(base, "meshbench", "tiles", "page")
	}
	return m
}

// withTiles answers for map tiles, and leaves everything else to next.
func (m *mapTiles) withTiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, tilesPath) {
			next.ServeHTTP(w, r)
			return
		}
		m.serve(w, r)
	})
}

func (m *mapTiles) serve(w http.ResponseWriter, r *http.Request) {
	name, at, ok := m.parse(strings.TrimPrefix(r.URL.Path, tilesPath))
	if !ok {
		http.Error(w, "no such map tile", http.StatusNotFound)
		return
	}
	data, err := m.tile(r.Context(), name, at)
	switch {
	case errors.Is(err, errNoTile):
		http.Error(w, err.Error(), http.StatusNotFound)
	case err != nil:
		http.Error(w, err.Error(), http.StatusBadGateway)
	default:
		w.Header().Set("Content-Type", http.DetectContentType(data))
		w.Header().Set("Cache-Control", "max-age=3600")
		_, _ = w.Write(data)
	}
}

type tileAt struct{ z, x, y int }

func (m *mapTiles) parse(path string) (string, tileAt, bool) {
	part := strings.Split(path, "/")
	if len(part) != 4 {
		return "", tileAt{}, false
	}
	var n [3]int
	for i, p := range part[1:] {
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 {
			return "", tileAt{}, false
		}
		n[i] = v
	}
	at := tileAt{n[0], n[1], n[2]}
	site, known := m.sites[part[0]]
	return part[0], at, known && at.z <= site.deep && at.x < 1<<at.z && at.y < 1<<at.z
}

// tile is the kept one while it is fresh, then the site's, then one made from
// the four beneath, then the kept one however old.
func (m *mapTiles) tile(ctx context.Context, name string, at tileAt) ([]byte, error) {
	kept, fresh := m.kept(name, at)
	if fresh {
		return kept, nil
	}
	data, err := m.fetch(ctx, name, at)
	if errors.Is(err, errNotPicture) && m.sites[name].halves && at.z < m.sites[name].deep {
		if made, ok := m.fromBelow(ctx, name, at); ok {
			data, err = made, nil
		}
	}
	if err == nil {
		m.keep(name, at, data)
		return data, nil
	}
	if kept != nil {
		return kept, nil
	}
	return nil, err
}

func (m *mapTiles) file(name string, at tileAt) string {
	return filepath.Join(m.dir, name, strconv.Itoa(at.z), strconv.Itoa(at.x), strconv.Itoa(at.y)+".img")
}

func (m *mapTiles) kept(name string, at tileAt) (data []byte, fresh bool) {
	if m.dir == "" {
		return nil, false
	}
	path := m.file(name, at)
	data, err := os.ReadFile(path)
	if err != nil || !isPicture(data) {
		return nil, false
	}
	info, err := os.Stat(path)
	return data, err == nil && time.Since(info.ModTime()) < tileKeep
}

// keep writes beside and renames, so a tile cut off by the program closing is
// never read as a whole one. A disk that will not take it costs a download
// next time and nothing now.
func (m *mapTiles) keep(name string, at tileAt, data []byte) {
	if m.dir == "" {
		return
	}
	path := m.file(name, at)
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
		return
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".part-*")
	if err != nil {
		return
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err != nil || cerr != nil || os.Rename(f.Name(), path) != nil {
		_ = os.Remove(f.Name())
	}
}

var errNotPicture = errors.New("the site sent a map tile that is not a picture")

func (m *mapTiles) fetch(ctx context.Context, name string, at tileAt) ([]byte, error) {
	url := strings.NewReplacer("{z}", strconv.Itoa(at.z), "{x}", strconv.Itoa(at.x), "{y}", strconv.Itoa(at.y)).Replace(m.sites[name].url)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	// The sites ask to be told which program is calling.
	req.Header.Set("User-Agent", "MeshBench/"+version.Version+" (+https://github.com/MeshBench/meshbench)")
	res, err := m.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNotFound {
		return nil, errNoTile
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the map site answered %s", res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, tileMax))
	if err != nil {
		return nil, err
	}
	if !isPicture(data) {
		return nil, errNotPicture
	}
	return data, nil
}

func isPicture(data []byte) bool {
	c, _, err := image.DecodeConfig(bytes.NewReader(data))
	return err == nil && c.Width > 0
}

// fromBelow makes a tile from the four that cover the same ground one zoom
// further in, at half their size.
func (m *mapTiles) fromBelow(ctx context.Context, name string, at tileAt) ([]byte, bool) {
	all := image.NewRGBA(image.Rect(0, 0, 2*tileSide, 2*tileSide))
	for i := range 4 {
		dx, dy := i%2, i/2
		child := tileAt{at.z + 1, 2*at.x + dx, 2*at.y + dy}
		data, fresh := m.kept(name, child)
		if !fresh {
			var err error
			if data, err = m.fetch(ctx, name, child); err != nil {
				return nil, false
			}
			m.keep(name, child, data)
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil || img.Bounds().Dx() != tileSide || img.Bounds().Dy() != tileSide {
			return nil, false
		}
		to := image.Rect(0, 0, tileSide, tileSide).Add(image.Pt(dx*tileSide, dy*tileSide))
		draw.Draw(all, to, img, img.Bounds().Min, draw.Src)
	}
	var out bytes.Buffer
	if png.Encode(&out, halved(all)) != nil {
		return nil, false
	}
	return out.Bytes(), true
}

// halved averages each two by two of from.
func halved(from *image.RGBA) *image.RGBA {
	to := image.NewRGBA(image.Rect(0, 0, from.Rect.Dx()/2, from.Rect.Dy()/2))
	for i := range to.Pix {
		x, y, c := (i%to.Stride)/4, i/to.Stride, i%4
		a := from.PixOffset(2*x, 2*y) + c
		b := a + from.Stride
		sum := int(from.Pix[a]) + int(from.Pix[a+4]) + int(from.Pix[b]) + int(from.Pix[b+4])
		to.Pix[i] = uint8((sum + 2) / 4)
	}
	return to
}
