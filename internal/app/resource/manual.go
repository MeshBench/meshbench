package resource

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware/unpack"
)

// The manual is the published documentation site, copied file by file: its
// pages are built by the publishing workflow and exist nowhere else, so the
// copy starts at the front page and follows every link, picture, stylesheet
// and font the site names under itself. What it finds is the site, readable
// from disk with no server. It is not pinned and hashed like the emulators,
// because the manual changes on every push and is pages to read, not code to
// run; a name has to stay inside the site, and the copy has a ceiling.
const manualSite = "https://meshbench.github.io/docs/3/"

// The site is about fifty pages and a few dozen pictures; past these limits
// whatever is being followed is not the manual.
const (
	manualFiles = 600
	manualBytes = 200 << 20
	manualFile  = 16 << 20
)

// manualRef is a reference in a page or a stylesheet: an attribute or a url().
// manualName is what a file of the site is called: plain path characters, so
// a fragment of the pages' own script that happens to sit in quotes is not
// taken for a link, and no scheme or absolute path gets through.
var manualName = regexp.MustCompile(`^[A-Za-z0-9._-][A-Za-z0-9._/-]*$`)

var manualRef = regexp.MustCompile(`(?:href|src)="([^"]+)"|url\(["']?([^"')]+)["']?\)`)

// Manual is the copy of the manual on this machine.
type Manual struct {
	Dir string // where the copy lives; the site is under it
}

// DefaultManual keeps the copy in the user's cache, beside the other downloads.
func DefaultManual() Manual {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return Manual{Dir: filepath.Join(base, "meshbench", "manual")}
}

// Index is the copy's front page, or "" when there is no copy.
func (m Manual) Index() string {
	p := filepath.Join(m.Dir, "docs-main", "index.html")
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

// Fetched is when the copy was taken, zero when there is none.
func (m Manual) Fetched() time.Time {
	st, err := os.Stat(filepath.Join(m.Dir, "docs-main"))
	if err != nil {
		return time.Time{}
	}
	return st.ModTime()
}

// Fetch replaces the copy with the manual as published now. The new copy is
// built beside the old and swapped in only once it is whole, so a failed
// fetch leaves the last good copy readable.
func (m Manual) Fetch(ctx context.Context, client *http.Client) error {
	if client == nil {
		client = http.DefaultClient
	}
	next := filepath.Join(m.Dir, "next")
	_ = os.RemoveAll(next)
	if err := os.MkdirAll(filepath.Join(next, "docs-main"), 0o755); err != nil {
		return err
	}
	if err := m.copySite(ctx, client, filepath.Join(next, "docs-main")); err != nil {
		_ = os.RemoveAll(next)
		return err
	}
	cur := filepath.Join(m.Dir, "docs-main")
	_ = os.RemoveAll(cur)
	if err := os.Rename(filepath.Join(next, "docs-main"), cur); err != nil {
		return err
	}
	now := time.Now()
	_ = os.Chtimes(cur, now, now)
	return os.RemoveAll(next)
}

// copySite follows the site from its front page into dir.
func (m Manual) copySite(ctx context.Context, client *http.Client, dir string) error {
	// The search index is loaded by the pages' script rather than linked, so
	// nothing would lead to it.
	seen := map[string]bool{"index.html": true, "search-index.json": true}
	queue := []string{"index.html", "search-index.json"}
	var total int64
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		body, err := get(ctx, client, manualSite+name, manualFile)
		if errors.Is(err, errNotFound) && name != "index.html" {
			// A broken link on the site is the site's to fix; the rest of the
			// manual is still worth having.
			continue
		}
		if err != nil {
			return err
		}
		if total += int64(len(body)); total > manualBytes {
			return fmt.Errorf("resource: the manual runs past %d MB", manualBytes>>20)
		}
		dst, err := unpack.Join(dir, name)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, body, 0o644); err != nil { //nolint:gosec // a page, readable by design
			return err
		}
		if ext := path.Ext(name); ext != ".html" && ext != ".css" {
			continue
		}
		for _, ref := range refs(name, body) {
			if !seen[ref] {
				if seen[ref] = true; len(seen) > manualFiles {
					return fmt.Errorf("resource: the manual names more than %d files", manualFiles)
				}
				queue = append(queue, ref)
			}
		}
	}
	return nil
}

// refs is every file under the site that a page or stylesheet at name points
// to, as a path from the site's root. Anything with a scheme, a fragment
// alone, or a path that climbs out of the site is left where it is.
func refs(name string, body []byte) []string {
	var out []string
	for _, m := range manualRef.FindAllSubmatch(body, -1) {
		r := string(m[1]) + string(m[2])
		if i := strings.IndexAny(r, "#?"); i >= 0 {
			r = r[:i]
		}
		if !manualName.MatchString(r) {
			continue
		}
		p := path.Clean(path.Join(path.Dir(name), r))
		if p == "." || strings.HasPrefix(p, "..") {
			continue
		}
		out = append(out, p)
	}
	return out
}

var errNotFound = errors.New("not on the site")

// get is one small file, refused past max bytes.
func get(ctx context.Context, client *http.Client, url string, max int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("resource: %s could not be fetched: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("resource: %s: %w", url, errNotFound)
	}
	if err := plain.Refused(resp); err != nil {
		return nil, fmt.Errorf("fetching the manual: %w", err)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err == nil && int64(len(body)) > max {
		err = fmt.Errorf("resource: %s is larger than a page should be", url)
	}
	return body, err
}
