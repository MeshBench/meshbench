package emulated

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeGitHub struct{ status int }

func (f fakeGitHub) RoundTrip(r *http.Request) (*http.Response, error) {
	body := `[]`
	if f.status == http.StatusOK && strings.Contains(r.URL.RawQuery, "page=1") {
		body = `[{"tag_name":"companion-v1.19.0","assets":[{"name":"LilyGo_TDeck_companion_radio_ble-v1.19.0-a292187.bin","browser_download_url":"https://example/x.bin","size":10}]}]`
	}
	return &http.Response{StatusCode: f.status, Status: http.StatusText(f.status),
		Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// A refused walk answers the last list that arrived, so a run of restarts
// that uses up GitHub's allowance does not empty the library of board images.
func TestARefusedCatalogueAnswersTheLastListKept(t *testing.T) {
	dir := t.TempDir()
	ok := &BoardCatalogue{CacheDir: dir, HTTP: &http.Client{Transport: fakeGitHub{http.StatusOK}}}
	if imgs, err := ok.ListAll(context.Background()); err != nil || len(imgs) != 1 {
		t.Fatalf("first walk: %d images, %v", len(imgs), err)
	}
	refused := &BoardCatalogue{CacheDir: dir, HTTP: &http.Client{Transport: fakeGitHub{http.StatusForbidden}}}
	imgs, err := refused.ListAll(context.Background())
	if err != nil || len(imgs) != 1 || imgs[0].Board != "LilyGo_TDeck" {
		t.Fatalf("refused walk answered %v, %v; want the kept T-Deck image", imgs, err)
	}
	empty := &BoardCatalogue{CacheDir: t.TempDir(), HTTP: &http.Client{Transport: fakeGitHub{http.StatusForbidden}}}
	if _, err := empty.ListAll(context.Background()); err == nil {
		t.Fatal("a refused walk with nothing kept should still fail")
	}
}
