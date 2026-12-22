// Which release of a tool is on this computer, and whether it is the one this
// build was written against.
//
// A tool is unpacked under a name with no release in it, because that is the
// name a boot looks for. Without a note of its own, a copy fetched a year ago
// was reported as whatever this build would fetch today, and nobody updating
// MeshBench was ever told their emulator had not come with it.
package resource

import (
	"os"
	"path/filepath"
	"strings"
)

// releaseNote is the file beside a tool naming the release it came from.
func (t *Toolchain) releaseNote(r toolRelease) string {
	return t.installedAt(r) + ".release"
}

func (t *Toolchain) noteRelease(r toolRelease) error {
	return os.WriteFile(t.releaseNote(r), []byte(r.Version+"\n"), 0o644) //nolint:gosec // a release name, not a secret
}

// installedRelease is what the note says, and empty for a copy fetched before
// there were notes.
func (t *Toolchain) installedRelease(r toolRelease) string {
	b, err := os.ReadFile(t.releaseNote(r))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// outdated reports whether what a boot would use is a downloaded copy of
// another release. A tool found beside the binary, or named by a setting, is
// not ours to judge: the first came with this build and the second is a choice.
func (t *Toolchain) outdated(r toolRelease) bool {
	a, ok := r.asset()
	if !ok {
		return false
	}
	if _, err := treeBytes(t.installedAt(r), a, t.Dir); err != nil {
		return false
	}
	if p, err := t.findElsewhere(r.Name); err == nil && p != "" {
		rel, err := filepath.Rel(t.Dir, p)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return false
		}
	}
	return t.installedRelease(r) != r.Version
}

// Outdated names the tools whose downloaded copy is another release than the
// one this build expects.
func (t *Toolchain) Outdated() []string {
	var out []string
	for _, r := range toolReleases {
		if t.outdated(r) {
			out = append(out, r.Name)
		}
	}
	return out
}
