package firmwarelib

import (
	"sort"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/sources"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// fleetGroup is the nodes sharing an application, a board and a build.
type fleetGroup struct {
	role, board, version string
	nodes                []string
}

// runs is whether a build filed under role is one the group's nodes start. A
// node given the Bluetooth companion starts that and no other; one given the
// companion alone starts it in whichever transport is here.
func (g fleetGroup) runs(role string) bool {
	base, _ := splitRole(role)
	return role == g.role || base == g.role
}

// installedIn is whether the group's build is on this computer, for the board
// it names: a host build of the same version starts no emulated node.
func (g fleetGroup) installedIn(installed []firmware.Installed) bool {
	for _, b := range installed {
		if g.runs(b.Role) && b.Version == g.version && boardKey(b.Board) == boardKey(g.board) {
			return true
		}
	}
	return false
}

// fleetGroups is what the open network's nodes run, each group with whether
// its build is here and the newer release from whoever published it.
func fleetGroups(nodes []scenario.Node, all []shelfBuild, read map[string]bool, installed []firmware.Installed) []map[string]any {
	var groups []*fleetGroup
	by := map[string]*fleetGroup{}
	for _, n := range nodes {
		if !n.Kind.RunsFirmware() {
			continue
		}
		g := fleetGroup{role: session.NodeRole(n), board: n.Firmware.Board, version: n.Firmware.Version}
		k := g.role + "\x00" + g.board + "\x00" + g.version
		if by[k] == nil {
			by[k] = &g
			groups = append(groups, &g)
		}
		by[k].nodes = append(by[k].nodes, n.Name)
	}
	sort.SliceStable(groups, func(i, j int) bool { return len(groups[i].nodes) > len(groups[j].nodes) })
	out := make([]map[string]any, 0, len(groups))
	for _, g := range groups {
		have := g.installedIn(installed)
		app, variant := splitRole(g.role)
		row := map[string]any{"role": g.role, "app": app, "variant": variant, "board": g.board, "version": g.version, "nodes": g.nodes, "on_disk": have}
		if cur, newer, ok := lineOf(all, *g); ok {
			row["source"], row["checked"] = cur.Source, read[cur.Source]
			if cur.fetch != nil && !have {
				row["fetch"] = cur.fetch
			}
			if newer != nil {
				row["newer"] = newerRow(*newer)
			}
		}
		out = append(out, row)
	}
	return out
}

func newerRow(b shelfBuild) map[string]any {
	row := map[string]any{"version": b.label, "role": b.LibraryRole(), "released": b.Released, "bytes": b.Bytes, "on_disk": b.onDisk}
	if b.fetch != nil && !b.onDisk {
		row["fetch"] = b.fetch
	}
	return row
}

// lineOf finds the build a group runs and the newer release from the same
// publisher. One of somebody's own is never behind anything.
func lineOf(all []shelfBuild, g fleetGroup) (cur shelfBuild, newer *shelfBuild, ok bool) {
	device := g.board
	if device == "" {
		device = hostDevice
	}
	for _, l := range shelfLines(all, device, nil) {
		if !g.runs(sources.Build{Role: l.role, Variant: l.variant}.LibraryRole()) {
			continue
		}
		for i, b := range l.builds {
			if b.label != g.version {
				continue
			}
			// The same version in two transports: the one that is here is
			// the one the node starts.
			if ok && (cur.onDisk || !b.onDisk) {
				continue
			}
			cur, newer, ok = b, nil, true
			if n := l.newest(); l.source != ownSource && n >= 0 && n < i {
				newer = &l.builds[n]
			}
		}
	}
	return cur, newer, ok
}
