package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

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
