package resource

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type answer map[string]string

func (a answer) Do(r *http.Request) (*http.Response, error) {
	body, ok := a[r.URL.String()]
	if !ok {
		return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found",
			Body: io.NopCloser(&bytes.Buffer{})}, nil
	}
	return &http.Response{StatusCode: http.StatusOK, ContentLength: int64(len(body)),
		Body: io.NopCloser(strings.NewReader(body))}, nil
}

// A bootloader whose bytes are not the pinned ones is not kept, so a board
// never boots through something nobody checked.
func TestABootloaderThatIsNotThePinnedOneIsRefused(t *testing.T) {
	r := bootloaders[0]
	b := &Bootloader{CacheDir: t.TempDir(), HTTP: answer{r.Hex.URL: ":00000001FF\n", r.Licence.URL: "MIT"}}
	err := b.Fetch(context.Background(), r.Name, r.Version, nil)
	if err == nil || !strings.Contains(err.Error(), "refusing to keep it") {
		t.Fatalf("fetch answered %v, want a refusal", err)
	}
	rows, _ := b.List(context.Background())
	if rows[0].State != Available {
		t.Fatalf("the row reads %s after a refused fetch, want available", rows[0].State)
	}
}
