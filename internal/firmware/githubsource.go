package firmware

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware/unpack"
)

// githubArchives is where GitHub serves any branch, tag, commit or pull
// request as one archive, which is a checkout without git: an ordinary
// computer has no git, and nothing here needs a history.
var githubArchives = "https://codeload.github.com/"

// ErrNoSuchSource is GitHub having nothing under that repository and ref. It
// answers a repository that is not there, a private one and a branch nobody
// made in the same way.
var ErrNoSuchSource = errors.New("nothing there")

// maxSourceArchive is more than any source tree fetched here comes to.
const maxSourceArchive = 512 << 20

// FetchGitHub puts repo, written owner/name, as it is at ref into dir,
// replacing what was there only once the whole of it has arrived.
func FetchGitHub(ctx context.Context, repo, ref, dir string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubArchives+repo+"/tar.gz/"+ref, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return plain.Error(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%s at %s: %w", repo, ref, ErrNoSuchSource)
	}
	if err := plain.Refused(resp); err != nil {
		return err
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	side, err := os.MkdirTemp(parent, ".fetching-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(side) }()
	archive := filepath.Join(side, "source.tar.gz")
	if err := saveTo(archive, io.LimitReader(resp.Body, maxSourceArchive)); err != nil {
		return plain.Error(err)
	}
	tree := filepath.Join(side, "tree")
	if err := unpack.Archive(archive, tree, unpack.TarGzip, nil); err != nil {
		return err
	}
	// The archive holds one folder, named for the repository and the ref.
	top, err := os.ReadDir(tree)
	if err != nil {
		return err
	}
	if len(top) != 1 || !top[0].IsDir() {
		return fmt.Errorf("the archive of %s at %s is not one folder", repo, ref)
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return moveIntoPlace(filepath.Join(tree, top[0].Name()), dir)
}

func saveTo(path string, r io.Reader) error {
	f, err := os.Create(path) //nolint:gosec // a folder this made a moment ago
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	return errors.Join(err, f.Close())
}

// moveIntoPlace renames a folder written a moment ago. Windows refuses while a
// virus scanner is still reading what is in it, so it is asked again for a while.
func moveIntoPlace(from, to string) error {
	for wait := 100 * time.Millisecond; ; wait *= 2 {
		err := os.Rename(from, to)
		if err == nil || runtime.GOOS != "windows" || wait > 10*time.Second {
			return err
		}
		time.Sleep(wait)
	}
}
