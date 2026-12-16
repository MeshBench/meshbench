package firmwarelib

import (
	"fmt"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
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
			return map[string]any{"node": name, "role": role,
				"current": n.Firmware.Version,
				"builds":  hostChoices(w.Library, role, n.Firmware.Version)}, nil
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
	return assetRoles[r] != ""
}

// releaseNumber is the version a release tag carries: v1.19.0 from
// repeater-v1.19.0, which versionParts would otherwise read as 0.19.0.
func releaseNumber(v string) string {
	if _, n := firmware.RoleVersionFromImageName(v); n != "" {
		return n
	}
	return v
}
