package session

import (
	"strings"
	"unicode"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// What a node may be. A verb that takes anything makes the mistake somebody
// else's to find: a mast nine kilometres high and a transmitter of ninety
// decibels were both placed, and both had links.
const (
	maxHeightM   = 1000
	maxTxDBm     = 40
	maxNameRunes = 64
)

// usableName refuses a name nobody could read or pick from a list. Letters of
// any alphabet, emoji and spaces inside it are all fine.
func usableName(name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return badParams("a node needs a name")
	case len([]rune(name)) > maxNameRunes:
		return badParams("a node's name can be up to %d characters, and that one is %d", maxNameRunes, len([]rune(name)))
	case strings.IndexFunc(name, unicode.IsControl) >= 0:
		return badParams("a node's name cannot hold line breaks or other control characters")
	}
	return nil
}

var kinds = []scenario.Kind{scenario.SimpleRepeater, scenario.AdvancedRepeater, scenario.Companion,
	scenario.RoomServer, scenario.SDRObserver, scenario.Emitter}

func kindNames() []string {
	out := make([]string, 0, len(kinds))
	for _, k := range kinds {
		out = append(out, string(k))
	}
	return out
}

func knownKind(k string) bool {
	for _, have := range kinds {
		if string(have) == k {
			return true
		}
	}
	return false
}

// MaxHeightM is the same limit for the domains outside this package.
const MaxHeightM = maxHeightM
