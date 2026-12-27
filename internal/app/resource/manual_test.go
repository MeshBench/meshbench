package resource

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// fakeSite serves the given files under /docs/3/ and 404s the rest.
func fakeSite(t *testing.T, files map[string]string) *http.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := srv.Client()
	c.Transport = rewrite{srv.URL, c.Transport}
	return c
}

// rewrite sends every request to the test server, path intact.
type rewrite struct {
	to   string
	next http.RoundTripper
}

func (r rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	out, err := http.NewRequestWithContext(req.Context(), req.Method, r.to+req.URL.Path, nil)
	if err != nil {
		return nil, err
	}
	return r.next.RoundTrip(out)
}

func TestManualCopiesTheSiteAndKeepsTheLastGoodCopy(t *testing.T) {
	m := Manual{Dir: t.TempDir()}
	good := fakeSite(t, map[string]string{
		"/docs/3/index.html":          `<a href="board-view.html#top">b</a><a href="https://elsewhere/">x</a><a href="../escape.html">e</a><link href="brand/site.css"><a href="gone.html">404</a><script>x.href="' + o.u + '"</script>`,
		"/docs/3/board-view.html":     `<img src="images/board.png"><a href="index.html">home</a>`,
		"/docs/3/brand/site.css":      `@font-face{src:url("fonts/a.woff2")}`,
		"/docs/3/brand/fonts/a.woff2": "font",
		"/docs/3/images/board.png":    "png",
		"/docs/3/search-index.json":   "[]",
	})
	if err := m.Fetch(context.Background(), good); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "board-view.html", "brand/site.css", "brand/fonts/a.woff2", "images/board.png", "search-index.json"} {
		if _, err := os.Stat(filepath.Join(m.Dir, "docs-main", f)); err != nil {
			t.Errorf("%s was not copied", f)
		}
	}
	bad := fakeSite(t, map[string]string{})
	if err := m.Fetch(context.Background(), bad); err == nil {
		t.Fatal("a site with no front page was accepted")
	}
	if b, _ := os.ReadFile(filepath.Join(m.Dir, "docs-main", "images", "board.png")); string(b) != "png" {
		t.Fatalf("a failed fetch disturbed the copy: %q", b)
	}
}
