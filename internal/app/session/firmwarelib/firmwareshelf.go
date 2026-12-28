package firmwarelib

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/sources"
)

// hostDevice is what a build for this computer is said to be for.
const hostDevice = string(sources.RunsHere)

// ownSource is the line holding builds no source offers: imported by hand,
// built from a branch, or left by a source since removed.
const ownSource = "yours"

// shelfBuild is one build wherever it is known from: the library's row and
// the source's offer of the same file are one of these, not two.
type shelfBuild struct {
	sources.Build
	device string
	label  string
	onDisk bool
	inUse  int
	fetch  map[string]any
}

// shelfLine is one publisher's builds of one program for one device, newest
// first: MeshCore's Bluetooth companion, or jhuebert's repeater.
type shelfLine struct {
	source, role, variant string
	builds                []shelfBuild
}

// newest is the line's newest release, which a pre-release is not.
func (l shelfLine) newest() int {
	for i, b := range l.builds {
		if !b.Pre {
			return i
		}
	}
	return -1
}

func registerFirmwareShelf(st *state.Store, s *session.Sim) {
	st.Handle("firmware.devices", func(w *state.World, p any) (any, error) {
		all, err := shelfBuilds(s, w)
		if err != nil {
			return nil, err
		}
		all = filterOf(p).of(all)
		rows := deviceRows(all)
		return map[string]any{"devices": rows, "count": len(rows)}, nil
	})
	st.Handle("firmware.shelf", func(w *state.World, p any) (any, error) {
		device, _ := session.StringField(p, "device")
		all, err := shelfBuilds(s, w)
		if err != nil {
			return nil, err
		}
		if device != "" && device != hostDevice {
			if d := sources.Device(device); d != "" {
				device = d
			}
		}
		names, order, err := sourceNames()
		if err != nil {
			return nil, err
		}
		if device != "" && len(shelfLines(all, device, order)) == 0 {
			return nil, fmt.Errorf("nothing is published for a board called %s", device)
		}
		lines := shelfLines(filterOf(p).of(all), device, order)
		rows, read := make([]map[string]any, 0, len(lines)), readSources()
		for _, l := range lines {
			rows = append(rows, lineRow(l, names[l.source], read[l.source]))
		}
		return map[string]any{"device": device, "lines": rows, "count": len(rows)}, nil
	})
	st.Handle("firmware.fleet", func(w *state.World, _ any) (any, error) {
		all, err := shelfBuilds(s, w)
		if err != nil {
			return nil, err
		}
		groups := fleetGroups(s.Nodes(), all, readSources(), firmware.ListInstalled(firmware.DefaultCacheDir()))
		return map[string]any{"groups": groups, "count": len(groups)}, nil
	})
}

// shelfFilter narrows the shelf: every part that is set has to hold.
type shelfFilter struct {
	source, role, variant string
	onDisk                bool
}

func filterOf(p any) shelfFilter {
	m, _ := p.(map[string]any)
	word := func(k string) string { v, _ := m[k].(string); return v }
	here, _ := session.BoolField(p, "on_disk")
	return shelfFilter{source: word("source"), role: firmware.CanonicalRole(word("role")), variant: word("variant"), onDisk: here}
}

// of is the builds the filter lets through. A variant is matched as a part of
// one, so ble finds ble_ps as well.
func (f shelfFilter) of(all []shelfBuild) []shelfBuild {
	if f == (shelfFilter{}) {
		return all
	}
	var out []shelfBuild
	for _, b := range all {
		part := "_" + b.Variant + "_"
		if (f.source == "" || b.Source == f.source) && f.takesRole(b.Role) &&
			(f.variant == "" || strings.Contains(part, "_"+f.variant+"_")) && (!f.onDisk || b.onDisk) {
			out = append(out, b)
		}
	}
	return out
}

// otherRole asks for every application that is not one of the three most
// nodes run: a sensor, an observer, a modem.
const otherRole = "other"

func (f shelfFilter) takesRole(role string) bool {
	if f.role == otherRole {
		return role != "simple_repeater" && role != "companion_radio" && role != "simple_room_server"
	}
	return f.role == "" || role == f.role
}

// shelfBuilds joins what the sources offer to what the library holds, by the
// name a fetched build is filed under.
func shelfBuilds(s *session.Sim, w *state.World) ([]shelfBuild, error) {
	if len(w.Library) == 0 {
		fillLibrary(s, w)
	}
	offered, err := filteredBuilds("", "", "", true)
	if err != nil {
		return nil, err
	}
	key := func(role, version, board string) string { return role + "\x00" + version + "\x00" + board }
	held := map[string]state.FirmwareRow{}
	// Counted from the nodes now: the library's own count is as old as its
	// last reading, which may have been of another network.
	using := map[string]int{}
	for _, n := range s.Nodes() {
		if n.Kind.RunsFirmware() {
			using[key(session.NodeRole(n), n.Firmware.Version, n.Firmware.Board)]++
		}
	}
	for _, r := range w.Library {
		base, _ := splitRole(r.Role)
		r.InUse = 0
		if r.OnDisk || r.Board == "" {
			r.InUse = using[key(base, r.Version, r.Board)]
			if r.Role != base {
				r.InUse += using[key(r.Role, r.Version, r.Board)]
			}
		}
		held[key(r.Role, r.Version, r.Board)] = r
	}
	out := make([]shelfBuild, 0, len(offered)+len(w.Library))
	seen := map[string]bool{}
	for _, b := range offered {
		sb := shelfBuild{Build: b, device: b.Device, label: b.Label()}
		board := b.Device
		switch {
		case b.Runs == sources.RunsHere:
			sb.device, board = hostDevice, ""
		case b.Device == "":
			sb.device = b.Board
		}
		if b.Runs != sources.RunsFlashOnly {
			k := key(b.LibraryRole(), sb.label, board)
			seen[k] = true
			r := held[k]
			sb.onDisk, sb.inUse = r.OnDisk, r.InUse
			if r.OnDisk {
				sb.Path = r.Path
			}
			sb.fetch = map[string]any{"verb": "firmware.source.fetch", "params": map[string]any{"source": b.Source, "file": b.File, "version": b.Version}}
		}
		out = append(out, sb)
	}
	published := map[string]bool{}
	for _, b := range publishedBuilds(s) {
		published[key(b.role, b.version, b.board)] = true
	}
	for _, row := range w.Library {
		k := key(row.Role, row.Version, row.Board)
		r := held[k]
		if !seen[k] && (r.OnDisk || published[k]) {
			out = append(out, libraryBuild(r, published[k]))
		}
	}
	return out, nil
}

// libraryBuild is a library row no source offered: a published build when the
// sources have not been read, otherwise one of somebody's own.
func libraryBuild(r state.FirmwareRow, published bool) shelfBuild {
	base, variant := splitRole(r.Role)
	b := sources.Build{Source: ownSource, Board: r.Board, Device: r.Board, Role: base, Variant: variant,
		Version: r.Version, Bytes: r.Bytes, Path: r.Path, Runs: sources.RunsEmulated}
	device := r.Board
	if r.Board == "" {
		device, b.Runs = hostDevice, sources.RunsHere
	}
	switch {
	case r.Board == "" && isRelease(r.Version):
		b.Source, b.Version = sources.Native, releaseNumber(r.Version)
	case r.Board == "" && published && !r.OnDisk:
		// A branch, such as main, built for this computer and offered for
		// download. Once here it cannot be told from one somebody built.
		b.Source, b.Pre = sources.Native, true
	case r.Board != "" && published:
		b.Source = sources.Official
	}
	sb := shelfBuild{Build: b, device: device, label: r.Version, onDisk: r.OnDisk, inUse: r.InUse}
	if published {
		sb.fetch = map[string]any{"verb": "firmware.download", "params": map[string]any{"role": r.Role, "version": r.Version, "board": r.Board}}
	}
	return sb
}

// splitRole is a library role as the application and what its name adds:
// companion_radio_ble is companion_radio, ble.
func splitRole(role string) (base, variant string) {
	for _, r := range []string{"companion_radio", "simple_repeater", "simple_room_server", "sensor"} {
		if v, ok := strings.CutPrefix(role, r+"_"); ok {
			return r, v
		}
	}
	return role, ""
}

// shelfLines groups one device's builds, or every device's where device is
// empty, into lines: by application, then publisher in the sources' order.
func shelfLines(all []shelfBuild, device string, order map[string]int) []shelfLine {
	at := map[string]int{}
	var lines []shelfLine
	for _, b := range all {
		if device != "" && b.device != device {
			continue
		}
		k := b.device + "\x00" + b.Role + "\x00" + b.Source + "\x00" + b.Variant
		i, ok := at[k]
		if !ok {
			i = len(lines)
			at[k] = i
			lines = append(lines, shelfLine{source: b.Source, role: b.Role, variant: b.Variant})
		}
		lines[i].builds = append(lines[i].builds, b)
	}
	for i := range lines {
		lines[i].builds = wholeOnly(lines[i].builds)
	}
	for _, l := range lines {
		sort.SliceStable(l.builds, func(i, j int) bool {
			a, b := l.builds[i], l.builds[j]
			// A date is the publisher's own order; without one on both, the
			// numbers are all there is to go by.
			if a.Released != "" && b.Released != "" && a.Released != b.Released {
				return a.Released > b.Released
			}
			return newerVersion(a.Version, b.Version)
		})
	}
	roles := map[string]int{"simple_repeater": 0, "companion_radio": 1, "simple_room_server": 2, "sensor": 3}
	rank := func(l shelfLine) (int, int, string) {
		o, listed := order[l.source]
		if !listed {
			o = len(order)
		}
		r, known := roles[l.role]
		if !known {
			r = len(roles)
		}
		return r, o, l.variant
	}
	sort.SliceStable(lines, func(i, j int) bool {
		ar, ao, av := rank(lines[i])
		br, bo, bv := rank(lines[j])
		if ar != br {
			return ar < br
		}
		if ao != bo {
			return ao < bo
		}
		return av < bv
	})
	return lines
}

// wholeOnly leaves out a file only real hardware can take where the same
// release has one that runs here: an ESP32 release publishes the application
// alone beside the whole flash, and listed together each release was there
// twice.
func wholeOnly(builds []shelfBuild) []shelfBuild {
	runs := map[string]bool{}
	for _, b := range builds {
		if b.Runs != sources.RunsFlashOnly {
			runs[b.label] = true
		}
	}
	out := builds[:0]
	for _, b := range builds {
		if b.Runs != sources.RunsFlashOnly || !runs[b.label] {
			out = append(out, b)
		}
	}
	return out
}

// sourceNames is each source's name and its place in the list.
func sourceNames() (map[string]string, map[string]int, error) {
	all, err := sourceStore().List()
	if err != nil {
		return nil, nil, err
	}
	names, order := map[string]string{ownSource: "Your own builds"}, map[string]int{}
	for i, src := range all {
		names[src.ID], order[src.ID] = src.Name, i
	}
	return names, order, nil
}

// readSources is which sources have said what they publish: a folder always,
// one on GitHub once it has been asked. Until then what is known of it is the
// builds that happen to be here, and the first of those is not its newest.
func readSources() map[string]bool {
	read := map[string]bool{}
	all, err := sourceStore().List()
	if err != nil {
		return read
	}
	for _, src := range all {
		read[src.ID] = src.Kind == sources.KindFolder || !neverRead(src.ID)
	}
	return read
}

// nativeRead is whether the builds for this computer have been looked up.
func nativeRead() bool { return !neverRead(sources.Native) }

func lineRow(l shelfLine, name string, read bool) map[string]any {
	n := l.newest()
	builds := make([]map[string]any, 0, len(l.builds))
	for i, b := range l.builds {
		row := map[string]any{"version": b.Version, "label": b.label, "role": b.LibraryRole(), "board": boardOf(b),
			"released": b.Released, "pre": b.Pre, "newest": i == n && read, "bytes": b.Bytes, "on_disk": b.onDisk,
			"in_use": b.inUse, "path": b.Path, "bootloader": ownBootloader(b.Path), "url": b.URL, "file": b.File, "sha256": b.SHA256, "runs": b.Runs, "why": b.Why}
		if b.Source != ownSource && b.Runs != sources.RunsHere {
			// What to say about the program rather than about this one build.
			row["called"], row["brings_bootloader"] = b.Called, b.Bootloader != nil
			row["published"], row["needs_bootloader"], row["needs_card"] = b.Board, b.Needs.Bootloader, b.Needs.CardRequired
		}
		if b.fetch != nil && !b.onDisk {
			row["fetch"] = b.fetch
		}
		builds = append(builds, row)
	}
	return map[string]any{"source": l.source, "source_name": name, "role": l.role, "variant": l.variant,
		"device": l.builds[0].device, "builds": builds}
}

// boardOf is the board a node pins with the build: none for this computer's.
func boardOf(b shelfBuild) string {
	if b.Runs == sources.RunsHere {
		return ""
	}
	return b.device
}

// deviceRows is every device a build exists for: this computer first, then
// boards that can be run here, then the rest, by name.
func deviceRows(all []shelfBuild) []map[string]any {
	type row struct {
		runs                  bool
		builds, onDisk, inUse int
	}
	by := map[string]*row{hostDevice: {runs: true}}
	for _, b := range all {
		r := by[b.device]
		if r == nil {
			r = &row{}
			by[b.device] = r
		}
		r.builds++
		r.inUse += b.inUse
		r.runs = r.runs || b.Runs != sources.RunsFlashOnly
		if b.onDisk {
			r.onDisk++
		}
	}
	names := make([]string, 0, len(by))
	for n := range by {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := names[i], names[j]
		if (a == hostDevice) != (b == hostDevice) {
			return a == hostDevice
		}
		if by[a].runs != by[b].runs {
			return by[a].runs
		}
		return strings.ToLower(a) < strings.ToLower(b)
	})
	out := make([]map[string]any, 0, len(names))
	for _, n := range names {
		r := by[n]
		out = append(out, map[string]any{"device": n, "runs_here": r.runs, "builds": r.builds, "on_disk": r.onDisk, "in_use": r.inUse})
	}
	return out
}

// ownBootloader is the bootloader somebody chose for a build, or one its
// publisher sends with it, by its file's name; "" is the usual one.
func ownBootloader(path string) string {
	if path == "" {
		return ""
	}
	if b := firmware.LoadBuildSettings(path).Bootloader; b != "" {
		return filepath.Base(b)
	}
	return ""
}
