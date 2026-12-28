// One build, in full - and changing what it is.
//
// The library lists builds; these two answer questions about one of them and
// act on it. Split out because a library row is deliberately a row: role,
// version, size, a tick. Where a build came from, what it actually is, and
// what has been decided about it are the questions somebody has once a build
// will not do what they expected, and there was nowhere to ask them.
package firmwarelib

import (
	"debug/elf"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

func registerFirmwareDetail(st *state.Store, s *session.Sim) {
	registerFirmwareDetails(st, s)
	registerFirmwareUpdate(st, s)
	registerNodeLinux(st, s)
}

func registerFirmwareDetails(st *state.Store, s *session.Sim) {
	st.Handle("firmware.details", func(w *state.World, p any) (any, error) {
		row, err := findBuildRow(w, s, p)
		if err != nil {
			return nil, err
		}
		out := map[string]any{
			"role": row.Role, "version": row.Version, "board": row.Board,
			"native": row.Native, "on_disk": row.OnDisk, "path": row.Path,
			"bytes": row.Bytes, "in_use": row.InUse,
			"kind": row.Facts.Kind, "bootable": row.Facts.Bootable,
			"flash_mb":      row.Facts.FlashMB,
			"card_required": row.Settings.CardRequired,
			"dialect":       dialectName(row.Settings),
			"bootloader":    row.Settings.Bootloader,
			"notes":         row.Settings.Notes,
			"symbols":       row.Settings.Symbols,
			"source":        row.Settings.Source,
			"watching":      row.Settings.Watch,
		}
		linuxDetails(out, row.Settings, row.Native)
		if !row.Modified.IsZero() {
			out["modified"] = row.Modified.UTC().Format("2006-01-02 15:04:05Z")
		}
		// Where the settings would be written, whether or not any exist: the
		// question "where does this live" is asked of a build that has none
		// as often as of one that has.
		if row.Path != "" {
			out["settings_path"] = firmware.SettingsPath(row.Path)
		}
		return out, nil
	})
}

func registerFirmwareUpdate(st *state.Store, s *session.Sim) {
	st.Handle("firmware.update", func(w *state.World, p any) (any, error) {
		row, err := findBuildRow(w, s, p)
		if err != nil {
			return nil, err
		}
		if !row.OnDisk {
			return nil, session.BadParams(
				"%s %s is not on this machine, so there is nothing to change - "+
					"download or import it first", row.Role, row.Version)
		}
		// Refused while something is running it, rather than moving a file an
		// emulator has open. On Linux the run would continue against a file
		// with no name and finish normally, which is worse than a refusal: the
		// change would appear to have had no effect.
		if err := refuseWhileBuildRuns(s, row); err != nil {
			return nil, err
		}

		in := firmware.Installed{
			Native: row.Native, Version: row.Version, Role: row.Role,
			Board: row.Board, Path: row.Path, Bytes: row.Bytes,
		}
		label := firstOf(namedOf(p, "label"), row.Version)
		newRole := firstOf(namedOf(p, "new_role"), row.Role)
		newBoard := firstOf(namedOf(p, "new_board"), row.Board)
		repinned := 0
		renamed := false
		if label != row.Version || newRole != row.Role || newBoard != row.Board {
			moved, err := firmware.Rename(firmware.DefaultCacheDir(), in, newRole, label, newBoard)
			if err != nil {
				return nil, err
			}
			renamed = true
			in = moved
			// Nodes pin a build by the name it had. Left alone they would
			// point at a name nothing answers to, and the failure would
			// arrive at the next start as "no image in the cache" - about a
			// build sitting in the library under its new name.
			repinned = repinFirmware(s, w, row, moved)
		}

		linux, setLinux, err := linuxOf(p)
		if err != nil {
			return nil, err
		}
		if setLinux && linux != nil && !in.Native {
			return nil, session.BadParams("%s %s is an image for a board, not a program for "+
				"this computer, so it cannot be started as a Linux build", in.Role, in.Version)
		}
		set := firmware.LoadBuildSettings(in.Path)
		if setLinux {
			set.Linux = linux
		}
		if notes, ok := session.NamedField(p, "notes"); ok {
			set.Notes = notes
		}
		if sym, ok := session.NamedField(p, "symbols"); ok {
			if err := checkSymbols(sym); err != nil {
				return nil, err
			}
			set.Symbols = sym
		}
		if boot, ok := session.NamedField(p, "bootloader"); ok {
			if err := emulated.SetBootloader(&set, boot, in.Path); err != nil {
				return nil, err
			}
		}
		if on, ok := session.BoolOf(p, "card_required"); ok {
			set.CardRequired = on
		}
		if d, ok := session.NamedField(p, "dialect"); ok {
			set.Dialect = normalDialect(d)
		}
		if err := firmware.SaveBuildSettings(in.Path, set); err != nil {
			return nil, err
		}
		fillLibrary(s, w)
		// A build that now insists on storage changes what every node running
		// it will boot with, and the node windows draw that.
		s.PublishCards(w)
		if renamed {
			w.Say(fmt.Sprintf("%s is now %s %s", row.Version, in.Role, in.Version))
		} else {
			w.Say("updated " + in.Role + " " + in.Version)
		}
		return map[string]any{
			"role": in.Role, "version": in.Version, "board": in.Board,
			"path": in.Path, "renamed": renamed, "repinned": repinned,
			"settings": map[string]any{
				"notes": set.Notes, "symbols": set.Symbols, "bootloader": set.Bootloader,
				"card_required": set.CardRequired, "dialect": dialectName(set),
				"linux": set.Linux,
			},
		}, nil
	})
}

// findBuildRow is which build a caller meant.
//
// Matched against the library rather than the cache directly, because the
// library is what they were looking at: it carries the published builds that
// are not on disk, the count of nodes using each, and the facts read at the
// last rebuild. A role or a board is needed only to break a tie, so the common
// case - one label, one build - is a single word.
func findBuildRow(w *state.World, s *session.Sim, p any) (state.FirmwareRow, error) {
	version := session.PrimaryString(p, "version")
	if version == "" {
		return state.FirmwareRow{}, session.BadParams("this needs a build's version or label")
	}
	role, _ := session.NamedField(p, "role")
	role = firmware.CanonicalRole(role)
	board, hasBoard := session.NamedField(p, "board")
	if len(w.Library) == 0 {
		fillLibrary(s, w)
	}
	var found []state.FirmwareRow
	for _, r := range w.Library {
		if r.Version != version {
			continue
		}
		if role != "" && r.Role != role {
			continue
		}
		if hasBoard && r.Board != board {
			continue
		}
		found = append(found, r)
	}
	switch len(found) {
	case 0:
		return state.FirmwareRow{}, session.BadParams(
			"no build called %q in the library%s", version, roleBoardSuffix(role, board, hasBoard))
	case 1:
		return found[0], nil
	}
	// Ambiguous rather than guessed at. Picking the first would act on a
	// different build from the one somebody is looking at, and a rename is
	// not something to be wrong about quietly.
	var which []string
	for _, r := range found {
		where := r.Board
		if where == "" {
			where = "this machine"
		}
		which = append(which, r.Role+" on "+where)
	}
	return state.FirmwareRow{}, session.BadParams(
		"%q names %d builds - say which with role and board: %s",
		version, len(found), strings.Join(which, ", "))
}

func roleBoardSuffix(role, board string, hasBoard bool) string {
	var parts []string
	if role != "" {
		parts = append(parts, "role "+role)
	}
	if hasBoard {
		if board == "" {
			parts = append(parts, "for this machine")
		} else {
			parts = append(parts, "board "+board)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return " with " + strings.Join(parts, " and ")
}

// refuseWhileBuildRuns turns away a change to a build a node is running.
func refuseWhileBuildRuns(s *session.Sim, row state.FirmwareRow) error {
	if s.Engine() == nil {
		return nil
	}
	for _, n := range s.Nodes() {
		if n.Firmware.Version != row.Version || n.Firmware.Board != row.Board {
			continue
		}
		if en, ok := s.Engine().NodeByName(n.Name); ok && en.Firmware != nil {
			return fmt.Errorf(
				"%s is running %s right now: stop it first, or the emulator "+
					"would go on reading a file that is no longer there",
				n.Name, row.Version)
		}
	}
	return nil
}

// repinFirmware points every node that named the old build at the new one.
func repinFirmware(s *session.Sim, w *state.World, was state.FirmwareRow, now firmware.Installed) int {
	n := 0
	for i := range s.Nodes() {
		if s.Nodes()[i].Firmware.Version != was.Version ||
			s.Nodes()[i].Firmware.Board != was.Board {
			continue
		}
		s.Nodes()[i].Firmware.Version = now.Version
		s.Nodes()[i].Firmware.Board = now.Board
		if s.Engine() != nil {
			s.Engine().PinFirmware(s.Nodes()[i].Name, now.Version)
		}
		for j := range w.Nodes {
			if w.Nodes[j].Name == s.Nodes()[i].Name {
				w.Nodes[j].Firmware = now.Version
			}
		}
		n++
	}
	return n
}

// namedOf is namedField without the second return, for a field whose absence
// and whose emptiness mean the same thing.
func namedOf(p any, name string) string {
	v, _ := session.NamedField(p, name)
	return v
}

// firstOf is the first of two that is not empty.
func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// normalDialect stores MeshCore's own vocabulary as no setting at all, so a
// build that says "meshcore" and one that says nothing are one build.
func normalDialect(d string) string {
	d = strings.ToLower(strings.TrimSpace(d))
	if d == firmware.DialectMeshCore {
		return ""
	}
	return d
}

// dialectName is what a build speaks, said: "meshcore" when nothing else is
// recorded.
func dialectName(set firmware.BuildSettings) string {
	if set.Dialect == "" {
		return firmware.DialectMeshCore
	}
	return set.Dialect
}

// checkSymbols refuses a symbols file that is not an ELF, which is all
// that could carry defmt's format strings; empty clears it.
func checkSymbols(path string) error {
	if path == "" {
		return nil
	}
	f, err := elf.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("there is no file at %s", path)
	}
	if err != nil {
		return fmt.Errorf("%s is not an ELF file, so it carries no symbols: %w", path, err)
	}
	return f.Close()
}
