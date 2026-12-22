// What a run would have to download before it could start, asked before
// starting it.
//
// A start that finds something missing gives up part way, with a sentence in
// the status line naming the file; the window had nothing to offer beyond
// that. Asked first, each missing piece comes back with the verb that fetches
// it, so the window can say what is missing and offer to get it.
package session

import (
	"slices"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// need is one thing a run is waiting for, the nodes that want it, and the verb
// that sees to it: a download, or a yes to running a board nobody has checked.
type need struct {
	Kind    string         `json:"kind"` // firmware, softdevice, emulator or permission
	Name    string         `json:"name"`
	Version string         `json:"version,omitempty"`
	Board   string         `json:"board,omitempty"`
	Why     string         `json:"why"`
	Nodes   []string       `json:"nodes"`
	Verb    string         `json:"verb"`
	Params  map[string]any `json:"params"`
	// Instead is a build already here that would do the job, for when the one
	// asked for cannot be had: somebody's own build, named in a file they
	// sent, is published nowhere and trying again never fetches it.
	Instead string `json:"instead,omitempty"`
	// Update marks something that is here, older than this build expects. The
	// run starts without it.
	Update bool `json:"update,omitempty"`
}

func registerRunNeeds(st *state.Store, s *Sim) {
	st.Handle("run.needs", func(_ *state.World, _ any) (any, error) {
		rows := s.runNeeds()
		waits := slices.ContainsFunc(rows, func(n need) bool { return !n.Update })
		return map[string]any{"needs": rows, "ready": !waits}, nil
	})
}

// runNeeds is every missing piece, one row each, the nodes waiting on it
// gathered together.
func (s *Sim) runNeeds() []need {
	byKey := map[string]*need{}
	var order []string
	add := func(n need, node string) {
		key := n.Kind + "|" + n.Name + "|" + n.Version + "|" + n.Board
		if byKey[key] == nil {
			byKey[key] = &n
			order = append(order, key)
		}
		byKey[key].Nodes = append(byKey[key].Nodes, node)
	}
	// The native builds the start gate would refuse, asked of the gate
	// itself, so the offer and the refusal never disagree. A node with
	// nothing pinned has nothing to download: Play says so in its own words.
	here := latestNativeByRole()
	for _, m := range s.missingBuilds() {
		if m.Emulated || m.Version == "" {
			continue
		}
		add(need{Kind: "firmware", Name: m.Role, Version: m.Version,
			Why: "the build these nodes run on this computer", Verb: "firmware.download",
			Params: map[string]any{"role": m.Role, "version": m.Version}, Instead: here[m.Role]}, m.Node)
	}
	wanted := s.EmulatorToolsNeeded()
	tools, old := missingTools(wanted), outdatedTools(wanted)
	installed := firmware.ListInstalled(firmware.DefaultCacheDir())
	for _, n := range s.Nodes() {
		if n.Kind.RunsFirmware() && n.Firmware.Emulated() {
			boardNeeds(n, tools, installed, add)
			toolUpdates(n, old, add)
			if b, err := hw.BoardByName(n.Firmware.Board); err == nil && s.mayEmulate(b) != nil {
				add(need{Kind: "permission", Name: b.Name, Board: b.Name,
					Why: "nobody has yet watched its own firmware start in MeshBench, so if it stays " +
						"silent, suspect MeshBench before the board",
					Verb: "sim.unverified_wiring", Params: map[string]any{"on": true}}, n.Name)
			}
		}
	}
	out := make([]need, 0, len(order))
	for _, k := range order {
		sort.Strings(byKey[k].Nodes)
		out = append(out, *byKey[k])
	}
	return out
}

// toolUpdates is the emulators a node runs in that are here in an older copy.
func toolUpdates(n scenario.Node, old []string, add func(need, string)) {
	for _, tool := range boardTools(n.Firmware.Board) {
		if slices.Contains(old, tool) {
			add(need{Kind: "emulator", Name: tool, Update: true,
				Why:  "the copy here is not the one this MeshBench expects, so some boards may not start or answer",
				Verb: "resource.fetch", Params: map[string]any{"name": tool, "kind": "toolchain"}}, n.Name)
		}
	}
}

// boardNeeds is what one emulated node is missing: its emulator, its image,
// and for an nRF52 image the SoftDevice it is linked above. missing is the
// emulator tools this machine has not got; installed is the cache, listed once.
func boardNeeds(n scenario.Node, missing []string, installed []firmware.Installed, add func(need, string)) {
	board, err := hw.BoardByName(n.Firmware.Board)
	if err != nil {
		return
	}
	for _, tool := range boardTools(board.Name) {
		if slices.Contains(missing, tool) {
			add(need{Kind: "emulator", Name: tool, Why: "the emulator " + spaced(board.Name) + " runs in",
				Verb: "resource.fetch", Params: map[string]any{"name": tool, "kind": "toolchain"}}, n.Name)
		}
	}
	// An image no download could make runnable - a Bluetooth companion - is
	// left to Play's own refusal, which says what to use instead.
	img, err := engine.BoardImageSpec(n, board)
	if err != nil {
		return
	}
	path, err := engine.LocateBoardImage(img, installed)
	if err != nil {
		name := img.Role
		if img.Transport != "" {
			name += "_" + img.Transport
		}
		add(need{Kind: "firmware", Name: name, Version: img.Version, Board: board.Name,
			Why: "the published image for " + spaced(board.Name), Verb: "firmware.download",
			Params: map[string]any{"role": name, "version": img.Version, "board": board.Name}}, n.Name)
		return
	}
	if v := emulated.SoftDeviceMissing(path); v != "" {
		add(need{Kind: "softdevice", Name: "s140", Version: v,
			Why: "Nordic's radio stack, which nRF52 images are built on top of", Verb: "resource.fetch",
			Params: map[string]any{"name": "s140", "version": v, "kind": "softdevice"}}, n.Name)
	}
}

// spaced is a board's name as a person writes it: Heltec v3, not Heltec_v3,
// and Heltec v4 for a profile named heltec_v4.
func spaced(name string) string {
	s := strings.ReplaceAll(name, "_", " ")
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
