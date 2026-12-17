package sources

import (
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

// role splits a published role word into the application and its variant.
func role(word, extra string) (string, string) {
	r := word
	switch word {
	case "repeater":
		r = "simple_repeater"
	case "room_server":
		r = "simple_room_server"
	case "companion":
		r = "companion_radio"
	}
	return r, extra
}
