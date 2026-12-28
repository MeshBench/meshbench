package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func plainTile(c color.Color) []byte {
	img := image.NewRGBA(image.Rect(0, 0, tileSide, tileSide))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// tileBench is the tile store against a site that answers from sent, and
// counts what it is asked for.
func tileBench(t *testing.T, sent func(path string) (int, []byte)) (ask func(string) *httptest.ResponseRecorder, asked map[string]int, m *mapTiles) {
	t.Helper()
	asked = map[string]int{}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.Path]++
		code, body := sent(r.URL.Path)
		w.WriteHeader(code)
		_, _ = w.Write(body)
	}))
	t.Cleanup(site.Close)
	m = &mapTiles{dir: t.TempDir(), client: site.Client(), sites: map[string]tileSite{
		"topo": {site.URL + "/{z}/{x}/{y}", true, 17}, "heights": {site.URL + "/{z}/{x}/{y}", false, 14}}}
	h := m.withTiles(http.NotFoundHandler())
	return func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tilesPath+path, nil))
		return w
	}, asked, m
}

func TestAMapTileIsFetchedOnceAndKept(t *testing.T) {
	up := true
	ask, asked, m := tileBench(t, func(string) (int, []byte) {
		if up {
			return 200, plainTile(color.White)
		}
		return 503, nil
	})
	for range 3 {
		if w := ask("topo/3/1/2"); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("answered %d %s", w.Code, w.Header().Get("Content-Type"))
		}
	}
	if asked["/3/1/2"] != 1 {
		t.Errorf("the site was asked %d times, not once", asked["/3/1/2"])
	}
	// Past its month, with the site down, the old one is better than none.
	old := time.Now().Add(-2 * tileKeep)
	if err := os.Chtimes(m.file("topo", tileAt{3, 1, 2}), old, old); err != nil {
		t.Fatal(err)
	}
	up = false
	if w := ask("topo/3/1/2"); w.Code != 200 || asked["/3/1/2"] != 2 {
		t.Errorf("an old tile with the site down answered %d after %d asks", w.Code, asked["/3/1/2"])
	}
	if w := ask("topo/3/1/3"); w.Code != http.StatusBadGateway {
		t.Errorf("a tile never seen, with the site down, answered %d", w.Code)
	}
}

// OpenTopoMap answers 200 with nothing in it for some tiles, and goes on doing
// so. The tiles beneath are whole.
func TestAnEmptyMapTileIsMadeFromTheFourBeneath(t *testing.T) {
	quarter := map[string]color.Color{"/12/2016/1276": color.RGBA{200, 0, 0, 255}, "/12/2017/1276": color.RGBA{0, 200, 0, 255},
		"/12/2016/1277": color.RGBA{0, 0, 200, 255}, "/12/2017/1277": color.RGBA{90, 90, 90, 255}}
	ask, asked, _ := tileBench(t, func(p string) (int, []byte) {
		if c, ok := quarter[p]; ok {
			return 200, plainTile(c)
		}
		return 200, nil
	})
	w := ask("topo/11/1008/638")
	img, err := png.Decode(w.Body)
	if w.Code != 200 || err != nil || img.Bounds().Dx() != tileSide {
		t.Fatalf("answered %d, %v", w.Code, err)
	}
	for at, want := range map[image.Point]color.Color{{X: 9, Y: 9}: quarter["/12/2016/1276"], {X: 200, Y: 9}: quarter["/12/2017/1276"],
		{X: 9, Y: 200}: quarter["/12/2016/1277"], {X: 200, Y: 200}: quarter["/12/2017/1277"]} {
		if got := img.At(at.X, at.Y); got != want {
			t.Errorf("at %v: %v, not %v", at, got, want)
		}
	}
	ask("topo/11/1008/638")
	if asked["/11/1008/638"] != 1 {
		t.Errorf("the made tile was not kept: asked %d times", asked["/11/1008/638"])
	}
	// Heights are numbers; an average of them written as colours is not one.
	if w := ask("heights/11/1008/638"); w.Code != http.StatusBadGateway {
		t.Errorf("an empty heights tile answered %d", w.Code)
	}
}

func TestOnlyMapTilesOfAKnownSiteAreFetched(t *testing.T) {
	ask, asked, _ := tileBench(t, func(string) (int, []byte) { return 404, nil })
	for _, p := range []string{"", "other/1/0/0", "topo/1/0", "topo/1/2/0", "topo/1/0/-1", "topo/18/0/0", "topo/1/0/x", "topo/../../0"} {
		if w := ask(p); w.Code != http.StatusNotFound {
			t.Errorf("%q answered %d", p, w.Code)
		}
	}
	if len(asked) != 0 {
		t.Errorf("the site was asked for %v", asked)
	}
	if w := ask("topo/1/0/0"); w.Code != http.StatusNotFound {
		t.Errorf("a tile the site does not have answered %d", w.Code)
	}
}
