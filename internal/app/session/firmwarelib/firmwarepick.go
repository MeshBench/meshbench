package firmwarelib

import (
	"fmt"
	"regexp"
	"strings"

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

// registerFirmwarePick answers which build a node should run on a board, so
// the window offers what the session would choose rather than a rule of its
// own.
func registerFirmwarePick(st *state.Store, s *session.Sim) {
	st.Handle("firmware.pick", func(w *state.World, p any) (any, error) {
		board, _ := session.StringField(p, "board")
		role, _ := session.StringField(p, "role")
		if board == "" || role == "" {
			return nil, fmt.Errorf("firmware.pick needs a board and a role")
		}
		fillLibrary(s, w)
		r, ok := pickImage(w.Library, board, role)
		if !ok {
			return nil, fmt.Errorf("no published %s build for %s yet", role, strings.ReplaceAll(board, "_", " "))
		}
		out := map[string]any{"board": board, "role": r.Role, "version": r.Version, "on_disk": r.OnDisk}
		if !r.OnDisk {
			out["fetch"] = map[string]any{"verb": "firmware.download",
				"params": map[string]any{"role": r.Role, "version": r.Version, "board": board}}
		}
		return out, nil
	})
}
