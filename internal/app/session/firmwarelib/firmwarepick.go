package firmwarelib

import (
	"fmt"
	"github.com/MeshBench/meshbench/internal/firmware"
	"regexp"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// official is a release tag, v1.19.0, rather than a branch build or a
// nightly: what a person putting a node on a board should be offered first.
var official = regexp.MustCompile(`^v\d`)

// pickImage is the build a node of this role runs on this board: the newest
// already on disk, else the newest official release that could be fetched,
// else the newest of anything. false when the library has none for the board.
func pickImage(rows []state.FirmwareRow, board, role string) (state.FirmwareRow, bool) {
	var best, bestRelease, bestDisk *state.FirmwareRow
	for i := range rows {
		r := &rows[i]
		if r.Board != board || !strings.Contains(r.Role, role) || r.Unavailable {
			continue
		}
		// The usb twin of a Bluetooth companion is the same firmware and
		// needs nothing connected to be useful, so it is the one picked for a
		// companion; a Bluetooth build runs where somebody chose it, and on
		// an ESP32 board it would be a download that could only fail.
		if strings.HasSuffix(r.Role, "_ble") {
			continue
		}
		newer := func(b *state.FirmwareRow) bool { return b == nil || newerVersion(r.Version, b.Version) }
		if newer(best) {
			best = r
		}
		if official.MatchString(r.Version) && newer(bestRelease) {
			bestRelease = r
		}
		if r.OnDisk && newer(bestDisk) {
			bestDisk = r
		}
	}
	for _, r := range []*state.FirmwareRow{bestDisk, bestRelease, best} {
		if r != nil {
			return *r, true
		}
	}
	return state.FirmwareRow{}, false
}

// spokenRole is a role as a person says it: "simple_room_server" is MeshCore's
// name for a folder.
func spokenRole(role string) string {
	switch {
	case role == "simple_repeater":
		return "repeater"
	case strings.HasPrefix(role, "companion"):
		return "companion"
	case role == "simple_room_server":
		return "room server"
	}
	return role
}

// nothingToPick says why there is no build to offer. That is three different
// answers, each with its own code, and only one of them is that MeshCore has
// not published the build.
func nothingToPick(c *catalogue, board, role string) error {
	name, role := strings.ReplaceAll(board, "_", " "), spokenRole(role)
	switch {
	case c.published == nil || c.fetching:
		return control.WithCode(control.Conflict,
			fmt.Errorf("still asking what is published for %s; try again in a few seconds", name))
	case c.boardsDown:
		return control.WithCode(control.Unavailable,
			fmt.Errorf("the list of published board images could not be fetched (GitHub refused or did not answer), so no %s build for %s is known; it is asked again in two minutes", role, name))
	}
	return control.WithCode(control.NotFound, fmt.Errorf("no published %s build for %s yet", role, name))
}

// registerFirmwarePick answers which build a node should run on a board, so
// the window offers what the session would choose rather than a rule of its
// own.
func registerFirmwarePick(st *state.Store, s *session.Sim) {
	st.Handle("firmware.pick", func(w *state.World, p any) (any, error) {
		board, _ := session.StringField(p, "board")
		role, _ := session.StringField(p, "role")
		role = firmware.CanonicalRole(role)
		if board == "" || role == "" {
			return nil, fmt.Errorf("firmware.pick needs a board and a role")
		}
		fillLibrary(s, w)
		r, ok := pickImage(w.Library, board, role)
		if !ok {
			startPublishedFetch(s, st)
			return nil, nothingToPick(catalogueOf(s), board, role)
		}
		out := map[string]any{"board": board, "role": r.Role, "version": r.Version, "on_disk": r.OnDisk}
		if !r.OnDisk {
			out["fetch"] = map[string]any{"verb": "firmware.download",
				"params": map[string]any{"role": r.Role, "version": r.Version, "board": board}}
		}
		return out, nil
	})
}
