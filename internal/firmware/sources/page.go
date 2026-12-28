package sources

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// pageFile is one download on a publisher's page: a link whose address says
// the board, channel and version, .../ota/<board>/<channel>/<version>/<file>,
// then the program where a board has more than one, the size, and the SHA-256.
// The checksum is part of the pattern, so a link without one is not a build.
var pageFile = regexp.MustCompile(`(?s)<a href="([^"]+/ota/([a-z0-9-]+)/[a-z]+/([0-9][A-Za-z0-9.+-]*)/([A-Za-z0-9._-]+\.(?:bin|zip)))">[^<]*</a>\s*(?:<build>([^<]*)</build>)?\s*<fmeta>\s*([0-9.]+) ([KM])iB\s*<code hash><span>([0-9a-f]{64})</span>`)

// pageBootloader is a page's own bootloader with its SoftDevice, which goes
// on an nRF52 board before any of its builds: .../ota/bootloader/fleet/<n>/.
// The packages beside it update that one, or put a maker's back.
var pageBootloader = regexp.MustCompile(`/ota/bootloader/fleet/[^/]+/[A-Za-z0-9_]+_legacy\.zip$`)

// pageRoles is the program each board's only download is, where neither the
// page nor the file's name says. The images name it themselves, as
// build=repeater. Every other is a companion.
var pageRoles = map[string]string{"sensecap-solar": "repeater", "thinknode-m7": "repeater"}

// FetchPage reads the builds a publisher lists on a web page of its own.
func FetchPage(ctx context.Context, h firmware.Doer, page string) ([]Release, error) {
	if h == nil {
		h = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, page, nil)
	if err != nil {
		return nil, err
	}
	resp, err := h.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", page, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if err := plain.Refused(resp); err != nil {
		return nil, fmt.Errorf("%s: %w", page, err)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", page, err)
	}
	rs := readPage(page, string(body))
	if len(rs) == 0 {
		return nil, fmt.Errorf("%s links to no .bin, .uf2 or .zip on its own site", page)
	}
	return rs, nil
}

// readPage is a page's downloads as releases, one for each version it lists.
// A file kept on another site than the page is left out.
func readPage(page, html string) []Release {
	home, err := url.Parse(page)
	if err != nil {
		return nil
	}
	var out []Release
	at := map[string]int{}
	var boot *Asset
	for _, m := range pageFile.FindAllStringSubmatch(html, -1) {
		u, err := home.Parse(m[1])
		if err != nil || u.Host != home.Host || u.Scheme != home.Scheme {
			continue
		}
		size, _ := strconv.ParseFloat(m[6], 64)
		size *= map[string]float64{"K": 1 << 10, "M": 1 << 20}[m[7]]
		a := Asset{Name: path.Base(u.Path), URL: u.String(), Size: int64(size), Digest: "sha256:" + m[8],
			Board: pageBoard(m[2]), Role: pageRole(m[2], m[4], m[5])}
		if m[2] == "bootloader" {
			if pageBootloader.MatchString(u.Path) {
				boot = &Asset{Name: a.Name, URL: a.URL, Size: a.Size, Digest: a.Digest}
			}
			continue
		}
		i, ok := at[m[3]]
		if !ok {
			i = len(out)
			at[m[3]] = i
			out = append(out, Release{Tag: m[3]})
		}
		out[i].Assets = append(out[i].Assets, a)
	}
	for _, r := range out {
		for i := range r.Assets {
			if strings.HasSuffix(r.Assets[i].Name, ".zip") {
				r.Assets[i].Bootloader = boot
			}
		}
	}
	if len(out) == 0 {
		return pageLinks(home, html)
	}
	return out
}

// firmwareLink is a link to a file that could be firmware.
var firmwareLink = regexp.MustCompile(`(?i)<a\s[^>]*href\s*=\s*["']?([^"'\s>]+\.(?:bin|uf2|zip)(?:\?[^"'\s>]*)?)["'\s>]`)

// pageLinks is every such link on a page that lays its downloads out its own
// way, as one release without a version: each file's name has to say it.
func pageLinks(home *url.URL, html string) []Release {
	var r Release
	seen := map[string]bool{}
	for _, m := range firmwareLink.FindAllStringSubmatch(html, -1) {
		u, err := home.Parse(strings.ReplaceAll(m[1], "&amp;", "&"))
		if err != nil || u.Host != home.Host || u.Scheme != home.Scheme || seen[u.Path] {
			continue
		}
		seen[u.Path] = true
		r.Assets = append(r.Assets, Asset{Name: path.Base(u.Path), URL: u.String()})
	}
	if len(r.Assets) == 0 {
		return nil
	}
	return []Release{r}
}

// pageBoard is the board an address names. Some carry the program the board
// had first, which says nothing about the others beside it.
func pageBoard(dir string) string {
	return strings.TrimSuffix(strings.TrimSuffix(dir, "-repeater"), "-companion")
}

func pageRole(dir, file, said string) string {
	word := strings.ReplaceAll(strings.TrimSpace(said), " ", "_")
	switch {
	case word != "":
	case strings.Contains(file, "-repeater-"):
		word = "repeater"
	case pageRoles[dir] != "":
		word = pageRoles[dir]
	default:
		word = "companion"
	}
	return firmware.CanonicalRole(word)
}

// readListed is an asset whose page said what it is for. A .bin there is the
// whole flash, bootloader and partition table included.
func readListed(a Asset, tag string) Build {
	format := strings.TrimPrefix(path.Ext(a.Name), ".")
	b := Build{Board: a.Board, Role: a.Role, Version: tag, File: a.Name, Format: format, Merged: format == "bin", Bootloader: a.Bootloader, ownBoot: format == "zip"}
	judge(&b)
	return b
}
