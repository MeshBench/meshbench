package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// shell is the window, as a script reaches it. The session's own verbs drive
// the network; these drive what the window shows - which bench, which node,
// which tab - and the Breadboard's session, which has no socket of its own.
// Each asks the window to do what the same click does, so a script and a
// person go through one path.
//
// Registered on the Field's session because that is the one the control
// socket serves; the Breadboard's verbs go through breadboard.do.
type shell struct {
	b     *Bridge
	bench *Breadboard

	mu  sync.Mutex
	saw ShellState
}

// ShellAsk is one request to the window: the verb and what it was given.
type ShellAsk struct {
	Verb   string         `json:"verb"`
	Params map[string]any `json:"params"`
}

// ShellState is what the window says it is showing, reported on every change.
type ShellState struct {
	Lens  string   `json:"lens"`
	Node  string   `json:"node"`
	Tab   string   `json:"tab"`
	Nodes []string `json:"nodes"`
	// The arrangement, which a saved view keeps: Full mode's mode and open
	// item, the Dock's tab, Guided or Full, the text size and the map layers.
	Mode   string          `json:"mode"`
	Item   string          `json:"item"`
	Dock   string          `json:"dock"`
	Guided bool            `json:"guided"`
	Scale  float64         `json:"scale"`
	Layers map[string]bool `json:"layers"`
	// The sizes dragged to, and the windows open beside the main one, which
	// only a saved view carries: nil in one kept before there were any.
	Sizes map[string]float64 `json:"sizes"`
	// Docks is where each mode's panels stand when they can be docked
	// anywhere, as the window keeps it: nothing here reads it.
	Docks map[string]any `json:"docks"`
	// Docking is whether they could be, when the view was kept. Nil in a view
	// from before it was kept, which leaves docking as the person has it.
	Docking *bool        `json:"docking"`
	Windows []SideWindow `json:"windows"`
}

// asked are the window verbs: each is passed to the window as it came.
var asked = []string{"shell.view", "shell.open", "shell.field", "shell.bench", "shell.select", "shell.tab",
	"shell.runs_on", "shell.battery", "shell.panel", "shell.link", "shell.wire", "shell.phone"}

func (sh *shell) register(st *state.Store) {
	for _, v := range asked {
		st.Handle(v, func(_ *state.World, p any) (any, error) {
			m, _ := p.(map[string]any)
			if sh.b.app == nil {
				return nil, fmt.Errorf("%s: no window is open", v)
			}
			sh.b.app.Event.Emit("shell", ShellAsk{Verb: v, Params: m})
			return map[string]any{"asked": v, "params": m}, nil
		})
	}
	st.Handle("shell.state", func(_ *state.World, _ any) (any, error) {
		sh.mu.Lock()
		defer sh.mu.Unlock()
		return sh.saw, nil
	})
	// Off the Field's store: the Breadboard is another session, and waiting
	// on it here - up to two minutes, or a whole boot the first time - held
	// the Field's clock, view and every other caller until it answered.
	st.HandleOutside("breadboard.do", func(_ context.Context, p any) (any, error) {
		return sh.do(p)
	})
}

// do runs one verb on the Breadboard's session, by the names the board shows.
func (sh *shell) do(p any) (any, error) {
	m, _ := p.(map[string]any)
	verb, _ := m["verb"].(string)
	if verb == "" {
		return nil, fmt.Errorf("breadboard.do needs a verb")
	}
	in := map[string]string{}
	if raw, ok := m["params"].(map[string]any); ok {
		keys := make([]string, 0, len(raw))
		for k := range raw {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			in[k] = text(raw[k])
		}
	}
	switch verb {
	case "nodes.place":
		return sh.placeOnBoard(in)
	case "bench.clear":
		return sh.clearBoard()
	case "bench.close":
		return sh.closeBoard()
	}
	r := sh.bench.Do(verb, in)
	if !r.OK {
		return nil, fmt.Errorf("%s", r.Said)
	}
	return map[string]any{"said": r.Said, "value": outwardValue(r.Value)}, nil
}

// outwardValue takes the board's name prefix off an answer, as Do already
// does for what it says: a script names Repeater and should be answered
// about Repeater.
func outwardValue(v any) any {
	j, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if json.Unmarshal([]byte(strings.ReplaceAll(string(j), boardPrefix, "")), &out) != nil {
		return v
	}
	return out
}

// text is a parameter as the bridge's forms send it: strings as they are,
// anything else as JSON.
func text(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	j, _ := json.Marshal(v)
	return string(j)
}

// Saw is the window reporting what it now shows, for shell.state.
func (b *Bridge) Saw(s ShellState) {
	if b.shell == nil {
		return
	}
	b.shell.mu.Lock()
	b.shell.saw = s
	b.shell.mu.Unlock()
}

// placeOnBoard is nodes.place on the Breadboard. The board the window draws is
// what the session is synced from, so a node placed in the session alone was
// on no drawing and the next sync deleted it again; and a name already on the
// board was placed a second time. It is added to the drawing instead, as the
// Parts list would, and answered once the session has it.
func (sh *shell) placeOnBoard(in map[string]string) (any, error) {
	name := strings.TrimSpace(in["name"])
	if name == "" {
		return nil, control.WithCode(control.BadParams, fmt.Errorf("nodes.place on the breadboard needs a name"))
	}
	k, ok := partKind(in["kind"])
	if !ok {
		return nil, control.WithCode(control.BadParams, fmt.Errorf("nodes.place: %q is not a part the breadboard has: repeater, companion, room_server or observer", in["kind"]))
	}
	if sh.onBoard(name) {
		return nil, control.WithCode(control.Conflict, fmt.Errorf("%s is already on the breadboard; names on one board are unique", name))
	}
	if sh.b.app == nil {
		return nil, fmt.Errorf("nodes.place on the breadboard: no window is open to draw it on")
	}
	sh.b.app.Event.Emit("shell", ShellAsk{Verb: "shell.place", Params: map[string]any{"name": name, "kind": k}})
	// The drawing syncs after the hand stops moving, under a second.
	for i := 0; i < 40; i++ {
		time.Sleep(250 * time.Millisecond)
		if sh.bench.has(name) {
			return map[string]any{"said": "placed " + name + " on the breadboard", "value": map[string]any{"placed": name}}, nil
		}
	}
	return nil, fmt.Errorf("asked the window to place %s, and the breadboard did not have it ten seconds later", name)
}

// onBoard is whether the drawing or the session already has name.
func (sh *shell) onBoard(name string) bool {
	sh.mu.Lock()
	drawn := sh.saw.Nodes
	sh.mu.Unlock()
	for _, n := range drawn {
		if strings.EqualFold(n, name) {
			return true
		}
	}
	return sh.bench.has(name)
}

// partKind is the board's letter for a kind, by either of the names it goes
// by: the Parts list's words or the session's.
func partKind(k string) (string, bool) {
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(k), "-", "_")) {
	case "", "r", "repeater", "simple_repeater":
		return "r", true
	case "c", "companion", "companion_radio":
		return "c", true
	case "s", "room", "room_server", "simple_room_server":
		return "s", true
	case "o", "observer", "sdr_observer":
		return "o", true
	}
	return "", false
}

// clearBoard takes every part and instrument off the Breadboard, as Start
// from > Clear the bench does, and answers once the session has let them go.
func (sh *shell) clearBoard() (any, error) {
	if sh.b.app == nil {
		return nil, fmt.Errorf("bench.clear: no window is open")
	}
	sh.b.app.Event.Emit("shell", ShellAsk{Verb: "shell.clear_bench", Params: map[string]any{}})
	for i := 0; i < 120; i++ {
		time.Sleep(250 * time.Millisecond)
		if sh.bench.count() == 0 {
			return map[string]any{"said": "cleared the breadboard", "value": map[string]any{"cleared": true}}, nil
		}
	}
	return nil, fmt.Errorf("asked the window to clear the breadboard, and %d nodes were still on it thirty seconds later", sh.bench.count())
}

// closeBoard closes the Breadboard, as its tab's close button does: every
// node on it stops and its session goes. Unsaved changes go with it; a script
// that wants them saves first.
func (sh *shell) closeBoard() (any, error) {
	if sh.b.app == nil {
		// Nothing draws it, so there is nothing to keep in step: close the
		// session directly.
		r := sh.bench.Close()
		return map[string]any{"said": r.Said, "value": map[string]any{"closed": true}}, nil
	}
	sh.b.app.Event.Emit("shell", ShellAsk{Verb: "shell.close_bench", Params: map[string]any{}})
	for i := 0; i < 240; i++ {
		time.Sleep(250 * time.Millisecond)
		if !sh.bench.isOpen() {
			return map[string]any{"said": "closed the breadboard; every node on it has stopped", "value": map[string]any{"closed": true}}, nil
		}
	}
	return nil, fmt.Errorf("asked the window to close the breadboard, and it was still open a minute later")
}
