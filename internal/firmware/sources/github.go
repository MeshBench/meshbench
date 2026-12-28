package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"strings"

	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// Release is one GitHub release as the API answers it, the part read here.
type Release struct {
	Tag       string  `json:"tag_name"`
	Pre       bool    `json:"prerelease"`
	Published string  `json:"published_at"`
	Assets    []Asset `json:"assets"`
}

// Asset is one file on a release.
type Asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
	// Board and Role are what a publisher's page said beside the file, for one
	// whose name does not say. GitHub gives neither.
	Board string `json:"board,omitempty"`
	Role  string `json:"role,omitempty"`
	// Bootloader is the package this build's publisher installs first, on
	// boards where its builds do not run behind the maker's.
	Bootloader *Asset `json:"bootloader,omitempty"`
}

// releasesRead is how many releases of a source are read: enough to reach
// every role of the newest version, where a publisher tags each role
// separately, and the one before it.
const releasesRead = 8

// ErrNoRepository is GitHub knowing nothing by that name, which no amount of
// trying again will change.
var ErrNoRepository = errors.New("GitHub has no repository called")

// Fetch asks GitHub for a source's newest releases.
func Fetch(ctx context.Context, h firmware.Doer, repo string) ([]Release, error) {
	if h == nil {
		h = http.DefaultClient
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases?per_page=%d", repo, releasesRead)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := h.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", repo, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w %s, or it is private", ErrNoRepository, repo)
	}
	if err := plain.Refused(resp); err != nil {
		return nil, fmt.Errorf("%s: %w", repo, err)
	}
	var rs []Release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&rs); err != nil {
		return nil, fmt.Errorf("%s: unreadable answer from GitHub: %w", repo, err)
	}
	return rs, nil
}

// manifestDevice is the device a web-flasher manifest is for:
// manifest-tdeck.json is the T-Deck's.
var manifestDevice = regexp.MustCompile(`^manifest-(.+)\.json$`)

// nativeName is a build for a computer: meshcore-<role>-<os>-<arch>.
var nativeName = regexp.MustCompile(`^meshcore-([a-z_]+)-([a-z0-9]+)-([a-z0-9]+)(\.exe)?$`)

// Builds turns one source's releases into builds, each judged for how it runs
// here. Pre-releases are left out unless the source includes them.
func Builds(src Source, rs []Release) []Build {
	out, _ := Read(src, rs)
	return out
}

// Read is Builds, and beside them the files that look like firmware whose
// names do not say what they are, for somebody to match.
func Read(src Source, rs []Release) (out, unread []Build) {
	for _, r := range rs {
		if r.Pre && !src.Pre {
			continue
		}
		devices := map[string]bool{}
		for _, a := range r.Assets {
			if m := manifestDevice.FindStringSubmatch(a.Name); m != nil {
				devices[m[1]] = true
			}
		}
		for _, a := range r.Assets {
			b, ok := read(a, r.Tag, devices)
			if !ok {
				if b, ok = unreadBuild(a.Name, r.Tag); !ok || nativeName.MatchString(a.Name) {
					continue
				}
			}
			src.settle(&b)
			// A tag that ends in the publisher's own name says it twice once
			// the label puts the source in front.
			b.Version = strings.TrimSuffix(b.Version, "-"+src.ID)
			b.Source, b.Pre, b.URL, b.Bytes = src.ID, r.Pre, a.URL, a.Size
			b.SHA256 = strings.TrimPrefix(a.Digest, "sha256:")
			if len(r.Published) >= 10 {
				b.Released = r.Published[:10]
			}
			if b.Role == "" {
				unread = append(unread, b)
				continue
			}
			out = append(out, b)
		}
	}
	return out, unread
}

// read is one asset as a build, by what its page said or by whichever of the four
// shapes its name has.
func read(a Asset, tag string, devices map[string]bool) (Build, bool) {
	if a.Board != "" {
		return readListed(a, tag), true
	}
	name := a.Name
	if m := nativeName.FindStringSubmatch(name); m != nil {
		if m[2] != runtime.GOOS || m[3] != runtime.GOARCH {
			return Build{}, false
		}
		v := tag
		if i := strings.LastIndex(tag, "-v"); i >= 0 {
			v = tag[i+1:]
		}
		return Build{Board: "this computer", Role: m[1], Version: v, Tag: tag, File: name, Format: "native", Runs: RunsHere}, true
	}
	if b, ok := ParseName(name); ok {
		judge(&b)
		return b, true
	}
	if b, ok := parseZephyr(name, tag); ok {
		judge(&b)
		return b, true
	}
	// A web flasher's image: <project>-<device>[-merged].bin beside the
	// manifest-<device>.json that names it. The release's tag is its version.
	if !strings.HasSuffix(name, ".bin") {
		return Build{}, false
	}
	stem := strings.TrimSuffix(name, ".bin")
	merged := strings.HasSuffix(stem, "-merged")
	stem = strings.TrimSuffix(stem, "-merged")
	i := strings.Index(stem, "-")
	if i < 0 || !devices[stem[i+1:]] {
		return Build{}, false
	}
	b := Build{Board: stem[i+1:], Role: "companion_radio", Variant: "usb", Version: tag, File: name, Format: "bin", Merged: merged}
	judge(&b)
	return b, true
}
