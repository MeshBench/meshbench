package firmwarelib

import (
	"fmt"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// registerFirmwareChoices answers "what could this node run instead", which
// Change build asks. It opened the generic form for node.set_firmware, which
// knew neither the node it was asked from nor what builds exist, and filled
// both with its examples: the wrong node and a version nobody publishes.
func registerFirmwareChoices(st *state.Store, s *session.Sim) {
	st.Handle("firmware.choices", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, session.BadParams("firmware.choices needs a node")
		}
		for _, n := range s.Nodes() {
			if n.Name != name {
				continue
			}
			if !n.Kind.RunsFirmware() {
				return nil, fmt.Errorf("%s runs no firmware, so it has no build to change", name)
			}
			if len(w.Library) == 0 {
				fillLibrary(s, w)
			}
			role := session.NodeRole(n)
			ok, _ := hw.EmulatableBoards()
			names := make([]string, 0, len(ok))
			for _, b := range ok {
				names = append(names, b.Name)
			}
			return map[string]any{"node": name, "role": role,
				"current": n.Firmware.Version, "board": n.Board,
				"builds":       hostChoices(w.Library, role, n.Firmware.Version, nativeRead()),
				"board_builds": boardChoices(withOlder(w.Library, older(p)), role, n.Board, names, older(p))}, nil
		}
		return nil, fmt.Errorf("no node called %s", name)
	})
}

// hostChoices is every build of role that runs on this computer, newest
// release first and builds of somebody's own after them, each saying whether
// it is here and whether it is what the node runs now. None is called the
// newest until its publisher has been read: the newest here is not that.
func hostChoices(lib []state.FirmwareRow, role, current string, read bool) []map[string]any {
	var rows []state.FirmwareRow
	for _, r := range lib {
		if r.Board == "" && baseRole(r.Role) == role && !r.Unavailable {
			rows = append(rows, r)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		ri, rj := isRelease(rows[i].Version), isRelease(rows[j].Version)
		if ri != rj {
			return ri
		}
		return newerVersion(releaseNumber(rows[i].Version), releaseNumber(rows[j].Version))
	})
	out := make([]map[string]any, 0, len(rows))
	for i, r := range rows {
		out = append(out, map[string]any{
			"version": r.Version, "role": r.Role, "on_disk": r.OnDisk,
			"bytes": r.Bytes, "current": r.Version == current,
			"release": isRelease(r.Version), "newest": read && i == 0 && isRelease(r.Version),
		})
	}
	return out
}

// isRelease is whether a version is a published release, named role-first
// as MeshCore tags them, rather than a branch or somebody's own label.
func isRelease(v string) bool {
	r, _ := firmware.RoleVersionFromImageName(v)
	return firmware.IsShortRole(r)
}

// releaseNumber is the version a release tag carries: v1.19.0 from
// repeater-v1.19.0, which versionParts would otherwise read as 0.19.0.
func releaseNumber(v string) string {
	// Cut by hand: a file name's reader takes the .1 of v1.17.1 for an
	// extension, which made it and v1.17.0 the same release.
	if i := strings.LastIndex(v, "-v"); i > 0 && firmware.IsShortRole(v[:i]) {
		return v[i+1:]
	}
	return v
}

// boardChoices is the newest build of role for each board that is known to
// boot under emulation, the node's own board first. A board that has never
// been watched booting is left out rather than offered to fail.
// older is the "older" parameter: every release of each board rather than its
// newest, for somebody testing what an old repeater does.
func older(p any) bool {
	m, _ := p.(map[string]any)
	v, _ := m["older"].(bool)
	return v
}

// withOlder adds every release the catalogue has ever published to the
// library's rows, which carry only the newest of each board, when all is set.
// From the cache, so it answers at once; a machine that has never read the
// catalogue offers what the library has.
func withOlder(lib []state.FirmwareRow, all bool) []state.FirmwareRow {
	if !all {
		return lib
	}
	seen := map[string]bool{}
	for _, r := range lib {
		seen[r.Role+"|"+r.Version+"|"+r.Board] = true
	}
	out := append([]state.FirmwareRow(nil), lib...)
	cat := &emulated.BoardCatalogue{CacheDir: firmware.DefaultCacheDir()}
	for _, img := range cat.Kept() {
		k := img.RoleName() + "|" + img.Version + "|" + img.Board
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, state.FirmwareRow{Role: img.RoleName(), Version: img.Version, Board: img.Board})
	}
	return out
}

func boardChoices(lib []state.FirmwareRow, role, own string, emulatable []string, all bool) []map[string]any {
	ok := map[string]string{}
	for _, b := range emulatable {
		ok[boardKey(b)] = b
	}
	best := map[string]state.FirmwareRow{}
	for _, r := range lib {
		if r.Board == "" || r.Unavailable || baseRole(r.Role) != role || ok[boardKey(r.Board)] == "" {
			continue
		}
		// Keyed by board alone for the newest of each, or by board and
		// version for every release of each.
		key := r.Board
		if all {
			key += "|" + r.Version
		}
		cur, seen := best[key]
		if !seen || newerVersion(releaseNumber(r.Version), releaseNumber(cur.Version)) || r.Version == cur.Version && r.OnDisk && !cur.OnDisk {
			best[key] = r
		}
	}
	rows := make([]state.FirmwareRow, 0, len(best))
	for _, r := range best {
		rows = append(rows, r)
	}
	mine := boardKey(own)
	sort.Slice(rows, func(i, j int) bool {
		oi, oj := boardKey(rows[i].Board) == mine, boardKey(rows[j].Board) == mine
		if oi != oj {
			return oi
		}
		if rows[i].Board != rows[j].Board {
			return rows[i].Board < rows[j].Board
		}
		return newerVersion(releaseNumber(rows[i].Version), releaseNumber(rows[j].Version))
	})
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"board": r.Board, "version": r.Version, "role": r.Role,
			"on_disk": r.OnDisk, "bytes": r.Bytes, "own": boardKey(r.Board) == mine,
		})
	}
	return out
}

// boardKey compares board names as people write them: a node imported as
// RAK4631 is the profile RAK_4631.
func boardKey(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
