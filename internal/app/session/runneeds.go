// What a run would have to download before it could start, asked before
// starting it.
//
// A start that finds something missing gives up part way, with a sentence in
// the status line naming the file; the window had nothing to offer beyond
// that. Asked first, each missing piece comes back with the verb that fetches
// it, so the window can say what is missing and offer to get it.
package session

import (
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// need is one thing to download, the nodes waiting on it, and how to get it.
type need struct {
	Kind    string         `json:"kind"` // firmware, softdevice or emulator
	Name    string         `json:"name"`
	Version string         `json:"version,omitempty"`
	Board   string         `json:"board,omitempty"`
	Why     string         `json:"why"`
	Nodes   []string       `json:"nodes"`
	Verb    string         `json:"verb"`
	Params  map[string]any `json:"params"`
}

func registerRunNeeds(st *state.Store, s *Sim) {
	st.Handle("run.needs", func(_ *state.World, _ any) (any, error) {
		rows := s.runNeeds()
		return map[string]any{"needs": rows, "ready": len(rows) == 0}, nil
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
	installed := firmware.ListInstalled(firmware.DefaultCacheDir())
	for _, n := range s.Nodes() {
		if !n.Kind.RunsFirmware() {
			continue
		}
		if !n.Firmware.Emulated() {
			role := NodeRole(n)
			if ok, _ := BuildAnswers(installed, role, n.Firmware.Version); !ok && n.Firmware.Version != "" {
				add(need{Kind: "firmware", Name: role, Version: n.Firmware.Version,
					Why: "the build these nodes run on this computer", Verb: "firmware.download",
					Params: map[string]any{"role": role, "version": n.Firmware.Version}}, n.Name)
			}
			continue
		}
		s.boardNeeds(n, add)
	}
	out := make([]need, 0, len(order))
	for _, k := range order {
		sort.Strings(byKey[k].Nodes)
		out = append(out, *byKey[k])
	}
	return out
}

// boardNeeds is what one emulated node is missing: its emulator, its image,
// and for an nRF52 image the SoftDevice it is linked above.
func (s *Sim) boardNeeds(n scenario.Node, add func(need, string)) {
	board, err := hw.BoardByName(n.Firmware.Board)
	if err != nil {
		return
	}
	for _, tool := range boardTools(board.Name) {
		if _, err := emulated.FindTool(tool); err != nil {
			add(need{Kind: "emulator", Name: tool, Why: "the emulator " + spaced(board.Name) + " runs in",
				Verb: "resource.fetch", Params: map[string]any{"name": tool, "kind": "toolchain"}}, n.Name)
		}
	}
	path, err := engine.BoardImageFor(n, board)
	if err != nil {
		role, transport := n.Firmware.Companion()
		name := string(role)
		if transport != "" {
			name += "_" + transport
		}
		add(need{Kind: "firmware", Name: name, Version: n.Firmware.Version, Board: board.Name,
			Why: "the published image for " + spaced(board.Name), Verb: "firmware.download",
			Params: map[string]any{"role": name, "version": n.Firmware.Version, "board": board.Name}}, n.Name)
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
