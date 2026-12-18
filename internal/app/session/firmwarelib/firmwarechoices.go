package firmwarelib

import (
	"fmt"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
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
				"builds":       hostChoices(w.Library, role, n.Firmware.Version),
				"board_builds": boardChoices(w.Library, role, n.Board, names)}, nil
		}
		return nil, fmt.Errorf("no node called %s", name)
	})
}

// hostChoices is every build of role that runs on this computer, newest
// release first and builds of somebody's own after them, each saying whether
// it is here and whether it is what the node runs now.
func hostChoices(lib []state.FirmwareRow, role, current string) []map[string]any {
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
			"release": isRelease(r.Version), "newest": i == 0 && isRelease(r.Version),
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
	if _, n := firmware.RoleVersionFromImageName(v); n != "" {
		return n
	}
	return v
}

// boardChoices is the newest build of role for each board that is known to
// boot under emulation, the node's own board first. A board that has never
// been watched booting is left out rather than offered to fail.
func boardChoices(lib []state.FirmwareRow, role, own string, emulatable []string) []map[string]any {
	ok := map[string]string{}
	for _, b := range emulatable {
		ok[boardKey(b)] = b
	}
	best := map[string]state.FirmwareRow{}
	for _, r := range lib {
		if r.Board == "" || r.Unavailable || baseRole(r.Role) != role || ok[boardKey(r.Board)] == "" {
			continue
		}
		cur, seen := best[r.Board]
		if !seen || newerVersion(releaseNumber(r.Version), releaseNumber(cur.Version)) || r.Version == cur.Version && r.OnDisk && !cur.OnDisk {
			best[r.Board] = r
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
		return rows[i].Board < rows[j].Board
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
