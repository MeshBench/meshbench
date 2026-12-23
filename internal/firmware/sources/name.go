package sources

import (
	"github.com/MeshBench/meshbench/internal/firmware"
	"path/filepath"
	"regexp"
	"strings"
)

// rolePattern finds the role in a MeshCore-style name, the board before it
// and anything the build adds after it. Boards carry hyphens, dots and
// underscores of their own, so the split is anchored on the role rather than
// on counting separators; the longer companion names come first because an
// alternation takes the first branch that fits.
var rolePattern = regexp.MustCompile(`(?i)^(.+?)_(companion_radio|companion|simple_repeater|repeater|room_server|sensor)((?:_[a-z0-9]+)*)-(.+)$`)

// commit is the short hash MeshCore's own releases put after the version.
var commit = regexp.MustCompile(`^[0-9a-f]{7,12}$`)

// ParseName reads a firmware file's name in the shape MeshCore publishes and
// the forks loosen: Heltec_v3_repeater-v1.19.0-a292187-merged.bin,
// Heltec_v3_repeater-v1.19.0-r2-merged.bin,
// Heltec_t114_repeater-PowerSaving17.1.6.uf2,
// Heltec_ct62_repeater-PowerSaving17.1.6-freshInstall-merged.bin. ok is false
// for a name that is not a firmware image at all.
func ParseName(name string) (b Build, ok bool) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if ext != "bin" && ext != "uf2" {
		return Build{}, false
	}
	m := rolePattern.FindStringSubmatch(strings.TrimSuffix(name, filepath.Ext(name)))
	if m == nil {
		return Build{}, false
	}
	b = Build{Board: m[1], File: name, Format: ext}
	b.Role, b.Variant = role(strings.ToLower(m[2]), strings.ToLower(strings.TrimPrefix(m[3], "_")))
	rest := m[4]
	for _, s := range []string{"-freshInstall-merged", "-merged"} {
		if strings.HasSuffix(rest, s) {
			rest, b.Merged = strings.TrimSuffix(rest, s), true
		}
	}
	// An upgrade is the application alone, for a board that already has the
	// rest; a seed is an OTA package. Neither is a whole image.
	for _, s := range []string{"-upgrade", "-seed"} {
		rest = strings.TrimSuffix(rest, s)
	}
	if i := strings.LastIndex(rest, "-"); i > 0 && commit.MatchString(rest[i+1:]) {
		rest = rest[:i]
	}
	b.Version = rest
	return b, b.Version != ""
}

// zephyrPattern is a name built from a Zephyr board target: the board, the
// chip and core it qualifies one with where there are several, the role, and
// the commit. rak4631-repeater-e6da09f.uf2,
// heltec_wifi_lora32_v3-esp32s3-procpu-companion-e6da09f-merged.bin,
// heltec_t114-companion-noscreen-e6da09f.uf2.
var zephyrPattern = regexp.MustCompile(`^(.+?)(?:-[a-z0-9]+-(?:procpu|hpcore|cpuapp))?-(companion|repeater|room_server|observer|forwarder|kiss_modem)(?:-([a-z0-9_]+))?-([0-9a-f]{7,12})(-merged|-update)?\.(bin|uf2)$`)

// parseZephyr reads such a name. It carries no version, so the release's tag
// is that, given as version.
func parseZephyr(name, version string) (Build, bool) {
	m := zephyrPattern.FindStringSubmatch(name)
	if m == nil {
		return Build{}, false
	}
	b := Build{Board: m[1], Variant: m[3], Version: version, File: name, Format: m[6], Merged: m[5] == "-merged"}
	b.Role = firmware.CanonicalRole(m[2])
	return b, true
}

// role splits a published role word into the application and its variant.
func role(word, extra string) (string, string) {
	return firmware.CanonicalRole(word), extra
}
