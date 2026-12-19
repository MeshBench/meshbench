package emulated

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// BoardImage is one published firmware for real hardware.
//
// The flasher at meshcore.io serves these; it is a browser client over the same
// GitHub release assets, and there is no separate manifest to consume. So the
// asset names are the catalogue:
//
//	Heltec_v3_repeater-v1.17.0-727fc05-merged.bin
//	└─ board ─┘└─ role ─┘└ version ┘└ sha ┘└ full flash image
type BoardImage struct {
	Board   string
	Role    string
	Version string
	Commit  string

	// Merged marks a complete flash image: bootloader, partition table and
	// application in one file. That is what an emulator wants handed to it; the
	// bare .bin is the application alone and boots nothing on its own.
	Merged bool

	// Format is the extension, without the dot. bin for ESP32 family, uf2 for
	// the nRF52 boards, and those are not interchangeable.
	Format string

	// Transport is how a companion build expects its client: ble or usb. Empty
	// for the roles that have no client. It is part of the asset name rather
	// than a build option, so the same board and version publishes both, and
	// only the usb one is any use here - an emulated node has no Bluetooth.
	Transport string

	Name  string
	URL   string
	Bytes int64

	// SHA256 as published, if the release carries one. Empty means the release
	// predates GitHub's digest field, which Ensure treats as nothing to check
	// against rather than as a reason to refuse the image.
	SHA256 string
}

// assetPattern splits a published asset name.
//
// Roles are lowercase words with underscores; boards are everything before
// them and may contain hyphens, dots and underscores of their own, so the split
// is anchored on the role rather than done by counting separators.
//
// A companion carries its transport in the same field - companion_radio_usb,
// companion_radio_ble - and the longer alternatives come first, because an
// alternation matches the first branch that fits rather than the best one.
var assetPattern = regexp.MustCompile(
	`^(?i)(.+?)_(companion_radio_ble|companion_radio_usb|companion_radio|companion|` +
		`repeater|room[-_]server)-v([0-9][^-]*)-([0-9a-f]+)(-merged)?\.(bin|uf2|hex|zip)$`)

// ParseAssetName reads a published asset name, or reports that it is not one.
func ParseAssetName(name string) (BoardImage, bool) {
	m := assetPattern.FindStringSubmatch(name)
	if m == nil {
		return BoardImage{}, false
	}
	role := strings.ToLower(strings.ReplaceAll(m[2], "-", "_"))
	var transport string
	if t := strings.TrimPrefix(role, "companion_radio_"); t != role {
		transport, role = t, "companion_radio"
	}
	// The tag says "repeater"; the application is called simple_repeater, and
	// that is the name the runner and the wiring both use.
	switch role {
	case "repeater":
		role = "simple_repeater"
	case "companion":
		role = "companion_radio"
	case "room_server":
		role = "simple_room_server"
	}
	return BoardImage{
		Board:     m[1],
		Role:      role,
		Transport: transport,
		Version:   "v" + m[3],
		Commit:    m[4],
		Merged:    m[5] != "",
		Format:    strings.ToLower(m[6]),
		Name:      name,
	}, true
}

// BoardCatalogue lists the published board images for a release.
//
// Same source as the flasher, and the same source NativeCatalogue already
// talks to, so a machine that can reach one can reach the other.
// OnProgress, when set, is called as bytes arrive so a download can show a
// bar rather than a single step that sits at zero until it finishes. A 1.2 MB
// image over a slow link is otherwise indistinguishable from a stall.
type BoardCatalogue struct {
	OnProgress func(done, total int64)

	// Repo is owner/name; empty means MeshCore's own.
	Repo string
	HTTP firmware.Doer

	// CacheDir is where downloads land.
	CacheDir string
}

func (c *BoardCatalogue) repo() string {
	if c.Repo == "" {
		return "meshcore-dev/MeshCore"
	}
	return c.Repo
}

// List returns every image published under a release tag.
//
// Tags are per role upstream - repeater-v1.17.0 carries no companion build - so
// listing is per tag rather than per version.
func (c *BoardCatalogue) List(ctx context.Context, tag string) ([]BoardImage, error) {
	var payload struct {
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/tags/%s", c.repo(), tag)
	body, err := c.get(ctx, url, "application/vnd.github+json")
	if err != nil {
		return nil, fmt.Errorf("firmware: listing %s: %w", tag, err)
	}
	defer func() { _ = body.Close() }()
	if err := json.NewDecoder(io.LimitReader(body, 32<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("firmware: unparseable release %s: %w", tag, err)
	}

	var out []BoardImage
	for _, a := range payload.Assets {
		img, ok := ParseAssetName(a.Name)
		if !ok {
			continue
		}
		img.URL, img.Bytes = a.URL, a.Size
		img.SHA256 = strings.TrimPrefix(a.Digest, "sha256:")
		out = append(out, img)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Board != out[j].Board {
			return out[i].Board < out[j].Board
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// ListAll returns every published board image, across every release.
//
// One paginated walk rather than a call per tag: GitHub returns each release
// with its assets inline, so asking for the releases list is asking for the
// whole catalogue. Asking per tag meant guessing which tags were worth asking
// about, and the guess was wrong - someone wanting a version from a year ago
// wants it precisely because it is not the newest.
//
// The last list that arrived is kept on disk and answered when GitHub will
// not answer. Sixty unauthenticated requests an hour run out after a few
// restarts, and a published image's address does not change, so yesterday's
// list still fetches today. Without it a refused walk left the library with no
// board images at all, and every template that names a board ran on this
// computer instead.
func (c *BoardCatalogue) ListAll(ctx context.Context) ([]BoardImage, error) {
	imgs, err := c.walkReleases(ctx)
	kept := filepath.Join(c.CacheDir, firmware.BoardDir, "published.json")
	if err == nil {
		if b, jerr := json.Marshal(imgs); jerr == nil && c.CacheDir != "" {
			_ = os.MkdirAll(filepath.Dir(kept), 0o755)
			if werr := os.WriteFile(kept+".part", b, 0o644); werr == nil {
				_ = os.Rename(kept+".part", kept)
			}
		}
		return imgs, nil
	}
	if c.CacheDir != "" {
		if b, rerr := os.ReadFile(kept); rerr == nil {
			var old []BoardImage
			if json.Unmarshal(b, &old) == nil && len(old) > 0 {
				return old, nil
			}
		}
	}
	return nil, err
}

// Kept is the catalogue as it was last read, from the cache and never the
// network, for an answer that has to come back at once. Nil when it has never
// been read on this machine.
func (c *BoardCatalogue) Kept() []BoardImage {
	if c.CacheDir == "" {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(c.CacheDir, firmware.BoardDir, "published.json"))
	if err != nil {
		return nil
	}
	var out []BoardImage
	if json.Unmarshal(b, &out) != nil {
		return nil
	}
	return out
}

// walkReleases is the whole catalogue as GitHub has it now.
func (c *BoardCatalogue) walkReleases(ctx context.Context) ([]BoardImage, error) {
	var out []BoardImage
	for page := 1; page <= maxReleasePages; page++ {
		var releases []struct {
			TagName string `json:"tag_name"`
			Assets  []struct {
				Name   string `json:"name"`
				URL    string `json:"browser_download_url"`
				Size   int64  `json:"size"`
				Digest string `json:"digest"`
			} `json:"assets"`
		}
		url := fmt.Sprintf("https://api.github.com/repos/%s/releases?per_page=100&page=%d",
			c.repo(), page)
		body, err := c.get(ctx, url, "application/vnd.github+json")
		if err != nil {
			if len(out) > 0 {
				// Rate limited partway through is still a usable catalogue,
				// and a shorter list beats an empty one.
				break
			}
			return nil, fmt.Errorf("firmware: listing releases: %w", err)
		}
		err = json.NewDecoder(io.LimitReader(body, 64<<20)).Decode(&releases)
		_ = body.Close()
		if err != nil {
			return nil, fmt.Errorf("firmware: unparseable releases: %w", err)
		}
		if len(releases) == 0 {
			break
		}
		for _, rel := range releases {
			for _, a := range rel.Assets {
				img, ok := ParseAssetName(a.Name)
				if !ok {
					continue
				}
				img.URL, img.Bytes = a.URL, a.Size
				img.SHA256 = strings.TrimPrefix(a.Digest, "sha256:")
				out = append(out, img)
			}
		}
		if len(releases) < 100 {
			break
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Board != out[j].Board {
			return out[i].Board < out[j].Board
		}
		if out[i].Role != out[j].Role {
			return out[i].Role < out[j].Role
		}
		return out[i].Version > out[j].Version // newest first
	})
	return out, nil
}

// maxReleasePages bounds the walk. A hundred releases a page and a repository
// that has never had a thousand: this is a runaway guard, not a limit anyone
// should reach.
const maxReleasePages = 10

// Runnable narrows a listing to what an emulator could actually boot.
//
// Two conditions, and both are about honesty rather than tidiness. A bare .bin
// is the application without a bootloader, so it starts nothing; and a board we
// have no wiring for cannot be pointed at a radio, which produces a driver
// reporting no chip and looks like a broken emulator.
func Runnable(images []BoardImage, wired func(board string) bool) []BoardImage {
	var out []BoardImage
	for _, img := range images {
		// A merged .bin for the ESP32 boards, a .uf2 for the nRF52 ones. The
		// nRF52 images are not merged - the bootloader and SoftDevice are
		// flashed separately on real hardware and supplied separately here -
		// so requiring "merged" would reject every one of them.
		switch img.Format {
		case "bin":
			if !img.Merged {
				continue
			}
		case "uf2":
		default:
			continue
		}
		if wired != nil && !wired(img.Board) {
			continue
		}
		out = append(out, img)
	}
	return out
}

// RoleName is the single string this image is known by outside the catalogue:
// its role with its transport, where it has one.
//
// The catalogue parses the two apart, which is right for the catalogue and
// wrong for everything that names a build by one string - the file it is stored
// as, the role it is listed under, the value scenario.Role carries for it. The
// library composed it in one place and the catalogue in another, and only the
// second was doing it, so every companion was offered under a name nothing else
// used: the row said companion_radio, the downloaded file said
// companion_radio_usb, and the row stayed "not downloaded" however many times
// it was pressed.
func (i BoardImage) RoleName() string {
	if i.Transport == "" {
		return i.Role
	}
	return i.Role + "_" + i.Transport
}

// BoardImagePath is where a downloaded image lives, and where the runner looks.
//
// The transport is part of the name because a board publishes both companion
// variants at one version: without it the two share a path, and which firmware
// a node runs comes down to which was downloaded last.
func BoardImagePath(cacheDir string, img BoardImage) string {
	return filepath.Join(cacheDir, firmware.BoardDir, img.Board,
		img.RoleName()+"-"+img.Version+"."+img.Format)
}

// Ensure downloads an image if it is not already cached, and returns its
// path. A cache hit is trusted only when it still carries the published
// digest; a mismatch there is corruption or a moved tag, and refetching is
// right where serving it is not.
func (c *BoardCatalogue) Ensure(ctx context.Context, img BoardImage) (string, error) {
	dst := BoardImagePath(c.CacheDir, img)
	if body, err := os.ReadFile(dst); err == nil && len(body) > 0 {
		if err := firmware.Verify(body, img.SHA256); err == nil {
			return dst, nil
		}
		_ = os.Remove(dst)
	}
	if img.URL == "" {
		return "", fmt.Errorf("firmware: %s has no download URL", img.Name)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", err
	}
	body, err := c.get(ctx, img.URL, "application/octet-stream")
	if err != nil {
		return "", fmt.Errorf("firmware: downloading %s: %w", img.Name, err)
	}
	defer func() { _ = body.Close() }()

	// Not executable: a flash image is data for an emulator, not a program for
	// this machine, and marking it runnable invites exactly that mistake.
	//
	// Written to a temporary name and renamed, so an interrupted download
	// cannot leave a half-file that looks cached and boots nothing.
	tmp := dst + ".part"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	var src io.Reader = body
	if c.OnProgress != nil && img.Bytes > 0 {
		src = &countingReader{r: body, total: img.Bytes, report: c.OnProgress}
	}
	// Hashed as it is written, rather than read back afterwards: a flash image
	// this size costs nothing extra to hash on the way past, and it means the
	// digest check happens before anything is renamed into place.
	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, hasher), src); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	if sum := hex.EncodeToString(hasher.Sum(nil)); img.SHA256 != "" && !strings.EqualFold(sum, img.SHA256) {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("firmware: %s: checksum mismatch: got %s, published %s",
			img.Name, sum, img.SHA256)
	}
	if err := os.Rename(tmp, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// get is the package's usual request shape: authenticated when the environment
// allows, because sixty unauthenticated calls an hour is one bad afternoon.
func (c *BoardCatalogue) get(ctx context.Context, url, accept string) (io.ReadCloser, error) {
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	if tok := os.Getenv("GITHUB_TOKEN"); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		if limited := rateLimited(resp); limited != nil {
			return nil, fmt.Errorf("%s returned %s: %w", url, resp.Status, limited)
		}
		return nil, fmt.Errorf("%s returned %s", url, resp.Status)
	}
	return resp.Body, nil
}

// RateLimitedError is GitHub refusing because this address has used its
// allowance, which reads otherwise as the catalogue being unreachable. Sixty
// unauthenticated requests an hour is a handful of board probes. Typed, so
// whoever reports a failed download can say this one plainly.
type RateLimitedError struct {
	// Until is when the allowance comes back; zero when GitHub did not say.
	Until time.Time
}

func (e *RateLimitedError) Error() string {
	when := ""
	if !e.Until.IsZero() {
		when = " until " + e.Until.Format("15:04")
	}
	return "GitHub's API allowance for this address is used up" + when +
		"; set GITHUB_TOKEN (export GITHUB_TOKEN=$(gh auth token)) to raise it. " +
		"Already-downloaded images keep working without it"
}

// rateLimited is the refusal when that is what resp is, and nil otherwise.
func rateLimited(resp *http.Response) *RateLimitedError {
	if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusTooManyRequests {
		return nil
	}
	if resp.Header.Get("X-RateLimit-Remaining") != "0" {
		return nil
	}
	e := &RateLimitedError{}
	if reset, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
		e.Until = time.Unix(reset, 0)
	}
	return e
}

// countingReader reports as it goes, throttled to whole percent so a slow
// link does not spend its time posting verbs instead of reading bytes.
type countingReader struct {
	r      io.Reader
	total  int64
	done   int64
	lastPc int
	report func(done, total int64)
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.done += int64(n)
	if c.total > 0 {
		pc := int(c.done * 100 / c.total)
		if pc != c.lastPc {
			c.lastPc = pc
			c.report(c.done, c.total)
		}
	}
	return n, err
}
