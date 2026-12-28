package sources

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/board"
)

// NoBoard is what a name is matched to when it is none of the boards
// MeshBench has, whatever it looks like.
const NoBoard = "none"

// Match is what somebody said a name a source publishes is.
type Match struct {
	// Name is the board as the source writes it, or, for a file whose name
	// says nothing MeshBench can read, that name without its version.
	Name string `json:"name"`
	// Device is the board profile it is, or NoBoard.
	Device string `json:"device"`
	// Role and Variant are the program, for a file that does not say.
	Role    string `json:"role,omitempty"`
	Variant string `json:"variant,omitempty"`
}

// Need is what one of a source's programs has to have on a board, put on every
// build of it that is fetched.
type Need struct {
	// Name is the board as published, and Role and Variant the program.
	Name    string `json:"name"`
	Role    string `json:"role"`
	Variant string `json:"variant,omitempty"`
	// Bootloader is the file it starts behind in place of the usual one.
	Bootloader   string `json:"bootloader,omitempty"`
	CardRequired bool   `json:"card_required,omitempty"`
}

func (n Need) covers(b Build) bool {
	return key(n.Name) == key(b.Board) && n.Role == b.Role && n.Variant == b.Variant
}

// match is what somebody said a published name is.
func (s Source) match(name string) (Match, bool) {
	i := slices.IndexFunc(s.Matches, func(m Match) bool { return key(m.Name) == key(name) })
	if i < 0 {
		return Match{}, false
	}
	return s.Matches[i], true
}

// settle puts what somebody said about a source's boards and programs over
// what a build's name says.
func (s Source) settle(b *Build) {
	if b.Runs == RunsHere {
		return
	}
	m, matched := s.match(b.Board)
	if matched && m.Role != "" {
		b.Role, b.Variant = m.Role, m.Variant
	}
	i := slices.IndexFunc(s.Needs, func(n Need) bool { return n.covers(*b) })
	if i >= 0 {
		b.Needs = s.Needs[i]
	}
	if !matched && i < 0 {
		return
	}
	device := b.Device
	if matched {
		if device = m.Device; device == NoBoard {
			device = ""
		} else if device != Device(b.Board) {
			b.Called = b.Board
		}
	}
	judgeFor(b, device)
}

// Named is one name a source publishes and the board it is taken for.
type Named struct {
	Name string `json:"name"`
	// Device is the board it is now, and Usual the one MeshBench takes it for
	// by itself; either is empty where there is none.
	Device string `json:"device"`
	Usual  string `json:"usual"`
	// Set is whether somebody chose Device.
	Set bool `json:"set"`
	// Role and Variant are the program somebody said an unread file is.
	Role    string `json:"role,omitempty"`
	Variant string `json:"variant,omitempty"`
	// Unread marks a file whose name does not say what program it is.
	Unread bool `json:"unread"`
	// Files is how many builds carry the name, and Example one of them.
	Files   int    `json:"files"`
	Example string `json:"example"`
}

// Names is every name among a source's builds, and every one somebody matched,
// those that are no board yet first.
func Names(src Source, builds, unread []Build) []Named {
	at := map[string]int{}
	var out []Named
	add := func(b Build, unread bool) {
		if b.Runs == RunsHere {
			return
		}
		i, ok := at[key(b.Board)]
		if !ok {
			i = len(out)
			at[key(b.Board)] = i
			out = append(out, Named{Name: b.Board, Usual: Device(b.Board), Example: b.File, Unread: unread})
		}
		out[i].Files++
	}
	for _, b := range builds {
		add(b, b.unread)
	}
	for _, b := range unread {
		add(b, true)
	}
	for _, m := range src.Matches {
		if _, ok := at[key(m.Name)]; !ok {
			at[key(m.Name)] = len(out)
			out = append(out, Named{Name: m.Name, Usual: Device(m.Name)})
		}
	}
	for i := range out {
		out[i].Device = out[i].Usual
		if m, ok := src.match(out[i].Name); ok {
			out[i].Set, out[i].Device, out[i].Role, out[i].Variant = true, m.Device, m.Role, m.Variant
		}
	}
	rank := func(n Named) int {
		switch {
		case n.Set:
			return 0
		case n.Device == "" && !n.Unread:
			return 1
		case n.Unread:
			return 3
		}
		return 2
	}
	sort.SliceStable(out, func(i, j int) bool {
		if a, b := rank(out[i]), rank(out[j]); a != b {
			return a < b
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// checkMatches is a list of matches as it is kept: one for each name, the
// boards by their profiles' own names, and none that says what MeshBench would
// have taken the name for anyway.
func checkMatches(ms []Match) ([]Match, error) {
	var out []Match
	seen := map[string]bool{}
	for _, m := range ms {
		if m.Name = strings.TrimSpace(m.Name); key(m.Name) == "" {
			return nil, fmt.Errorf("a board match needs the name the source uses")
		}
		if seen[key(m.Name)] {
			return nil, fmt.Errorf("%s is in the list twice", m.Name)
		}
		seen[key(m.Name)] = true
		if m.Device != NoBoard {
			p, err := board.BoardByName(m.Device)
			if err != nil {
				return nil, fmt.Errorf("%s: MeshBench has no board called %q", m.Name, m.Device)
			}
			m.Device = p.Name
		}
		m.Role = firmware.CanonicalRole(m.Role)
		if m.Role == "" && m.Device == Device(m.Name) {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

// SetNeed keeps what one of a source's programs needs, in place of what was
// said before; one that needs nothing is dropped. device, where it is given,
// is the board its name is.
func (s Store) SetNeed(id string, n Need, device string) (Source, error) {
	all, i, err := s.find(id)
	if err != nil {
		return Source{}, err
	}
	src := all[i]
	src.Needs = slices.DeleteFunc(slices.Clone(src.Needs), func(x Need) bool {
		return key(x.Name) == key(n.Name) && x.Role == n.Role && x.Variant == n.Variant
	})
	if n.Bootloader != "" || n.CardRequired {
		src.Needs = append(src.Needs, n)
	}
	if device != "" {
		m, _ := src.match(n.Name)
		m.Name, m.Device = n.Name, device
		ms := slices.DeleteFunc(slices.Clone(src.Matches), func(x Match) bool { return key(x.Name) == key(n.Name) })
		if src.Matches, err = checkMatches(append(ms, m)); err != nil {
			return Source{}, err
		}
	}
	return s.keep(all, i, src)
}

// notFirmware is a file beside a build that is not one: an ESP32 build's other
// parts, a filesystem, or an update to a board that already runs the firmware.
var notFirmware = regexp.MustCompile(`(?i)bootloader|partition|boot_app0|littlefs|spiffs|softdevice|[-_](?:ota|update|upgrade|seed)\b`)

// versionIn is the version in a file's name and what stands before it.
var versionIn = regexp.MustCompile(`^(.+?)[-_. ][vV]?(\d+\.\d+[A-Za-z0-9.+]*(?:-[A-Za-z0-9.]+)*)$`)

// wholeWords are what publishers add to the name of a whole flash image.
var wholeWords = regexp.MustCompile(`(?i)[-_](?:freshInstall-merged|merged|factory|full)$`)

// unreadBuild is a file that looks like firmware and does not say for which
// board or what program, named by what it says without its version. Once
// somebody matches the name it is taken as a whole image: the library looks
// inside it and says so where it is not.
func unreadBuild(name, tag string) (Build, bool) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if ext != "bin" && ext != "uf2" && ext != "zip" || notFirmware.MatchString(name) {
		return Build{}, false
	}
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if _, ok := ParseName(stem + ".uf2"); ok {
		// An update package beside the image it was made from.
		return Build{}, false
	}
	stem = wholeWords.ReplaceAllString(stem, "")
	version := tag
	if m := versionIn.FindStringSubmatch(stem); m != nil {
		stem = m[1]
		if version == "" {
			version = m[2]
		}
	} else if tag != "" {
		stem = strings.TrimSuffix(strings.TrimSuffix(stem, tag), "-")
	}
	if version == "" {
		version = "current"
	}
	return Build{Board: stem, Version: version, File: name, Format: ext, Merged: true, unread: true}, key(stem) != ""
}
