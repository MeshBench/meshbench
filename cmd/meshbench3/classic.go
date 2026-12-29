package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// classicUI is the classic window's verbs, as MeshBench 3 understands them.
// Scripts written against the classic app ask for panels, views, windows and
// the camera by the names that app had; each is translated to what this
// window has and handed to it as a shell request, so a script that worked
// there keeps working here without knowing which window it is driving.
type classicUI struct {
	b *Bridge
}

var _ session.UI = (*classicUI)(nil)

// classicViews are the classic app's views, and the mode each became.
var classicViews = map[string]string{
	"plan": "build", "run": "run", "debug": "explain", "validate": "compare", "app": "connect",
}

// classicPanels are the classic app's panels and where each lives now: an
// item of Full mode, a tab of the Dock as "dock:" and its name, or a section
// of the System screen as "system:" and its name. Empty is
// the Field itself, for the panels that were the map and the selection.
var classicPanels = map[string]string{
	"boards": "board", "boundary": "area", "budget": "linkb", "compare": "exp",
	"configuration": "radio", "console": "consoles", "energy": "energy",
	"events": "dock:Events", "experiment log": "exp", "firmware": "library",
	"firmware images": "library", "fleet": "fleet", "import": "import",
	"inspector": "", "licences": "system:licences", "link": "linkb", "live feed": "feed",
	"logs": "workspace", "map": "", "matrix": "exp", "nodes": "dock:Nodes",
	"nodes running": "consoles", "packet": "packet", "packet timeline": "dock:Timeline",
	"planning": "coverage", "provisioning": "fleet", "resources": "resources",
	"results": "exp", "runs": "exp", "schedule": "sched", "scoreboard": "stats",
	"setup": "resources", "sweep": "exp", "timelines": "dock:Timeline",
	"validate": "validate", "waterfall": "wf",
}

// classicTabs are the classic node window's tabs by the tab each became.
var classicTabs = map[string]string{
	"hardware": "Device", "board": "Device", "antenna": "Radio", "output": "Console",
	"companion": "Connect", "radio": "Radio", "console": "Console", "overview": "Overview",
	"power": "Power", "connect": "Connect", "device": "Device",
	"settings": "Overview", "stats": "Overview", "activity": "Overview", "sdr": "Overview",
}

// mapLayers are the layers the map draws, by the names its buttons show.
var mapLayers = []string{"Links", "Labels", "Traffic", "Coverage", "Terrain", "Buildings", "Regions", "Study area"}

// ask hands the window one translated request.
func (c *classicUI) ask(verb string, p map[string]any) error {
	if c.b.app == nil {
		return fmt.Errorf("no window is open")
	}
	c.b.app.Event.Emit("shell", ShellAsk{Verb: verb, Params: p})
	return nil
}

// where is a panel or item name as this window has it.
func where(name string) (string, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if to, ok := classicPanels[n]; ok {
		return to, true
	}
	for _, m := range modes {
		for _, g := range m.Groups {
			for _, it := range g.Items {
				if it.ID == n || strings.EqualFold(it.Name, name) {
					return it.ID, true
				}
			}
		}
	}
	return "", false
}

func (c *classicUI) ShowView(name string) error {
	n := strings.ToLower(name)
	if m, ok := classicViews[n]; ok {
		return c.ask("shell.mode", map[string]any{"mode": m})
	}
	if n == "bench" {
		return c.ask("shell.view", map[string]any{"view": "breadboard"})
	}
	for _, m := range modes {
		if m.ID == n || strings.EqualFold(m.Name, name) {
			return c.ask("shell.mode", map[string]any{"mode": m.ID})
		}
	}
	switch n {
	case "guided", "full", "start", "map", "field", "breadboard":
		return c.ask("shell.view", map[string]any{"view": n})
	}
	return fmt.Errorf("no view %q; there is: Plan, Run, Debug, Validate, Bench, App, or a mode of Full", name)
}

// PanelNames is the classic names and this window's own items, every one of
// which panel.open takes.
func (c *classicUI) PanelNames() []string {
	var out []string
	for n := range classicPanels {
		out = append(out, n)
	}
	for _, m := range modes {
		for _, g := range m.Groups {
			for _, it := range g.Items {
				out = append(out, it.ID)
			}
		}
	}
	sort.Strings(out)
	return out
}

func (c *classicUI) Quit() {
	if c.b.app != nil {
		c.b.app.Quit()
	}
}

func (c *classicUI) CentreMap(lat, lon, zoom float64) {
	_ = c.ask("shell.camera", map[string]any{"lat": lat, "lon": lon, "zoom": zoom})
}
func (c *classicUI) FitMap() { _ = c.ask("shell.camera", map[string]any{"fit": true}) }

// FitMapOnOpen does nothing: this window frames a network as it opens.
func (c *classicUI) FitMapOnOpen() {}

func (c *classicUI) ZoomMap(factor float64) {
	_ = c.ask("shell.camera", map[string]any{"factor": factor})
}
func (c *classicUI) FilterMap(q string) { _ = c.ask("shell.filter", map[string]any{"query": q}) }

func (c *classicUI) SetTool(name string) error {
	t, ok := map[string]string{"": "", "select": "", "pan": "", "box": "box", "move": "move",
		"measure": "measure", "ruler": "measure"}[strings.ToLower(name)]
	if !ok {
		return fmt.Errorf("no tool %q; there is: select, box, move, measure", name)
	}
	return c.ask("shell.tool", map[string]any{"tool": t})
}

func (c *classicUI) SetLayer(name string, on bool) error {
	for _, l := range mapLayers {
		if strings.EqualFold(l, name) {
			if err := c.ask("shell.layer", map[string]any{"name": l, "on": on}); err != nil {
				return err
			}
			c.settle(func(s ShellState) bool { return s.Layers[l] == on })
			return nil
		}
	}
	return fmt.Errorf("no layer %q; there is: %s", name, strings.Join(mapLayers, ", "))
}

// Layers is what the window last said it draws.
func (c *classicUI) Layers() map[string]bool {
	c.b.shell.mu.Lock()
	defer c.b.shell.mu.Unlock()
	out := map[string]bool{}
	for k, v := range c.b.shell.saw.Layers {
		out[k] = v
	}
	return out
}

func (c *classicUI) OpenNodeWindow(node, tab string) (string, error) {
	t := classicTabs[strings.ToLower(tab)]
	if t == "" {
		t = "Overview"
	}
	if r := c.b.openWindowAt(node, "node", t); !r.OK {
		return "", fmt.Errorf("%s", r.Said)
	}
	return t, nil
}

func (c *classicUI) OpenBoardView(node, _ string) (string, error) {
	return c.OpenNodeWindow(node, "device")
}

func (c *classicUI) OpenOutputWindow(node, _ string) error {
	if r := c.b.openWindowAt(node, "output", ""); !r.OK {
		return fmt.Errorf("%s", r.Said)
	}
	return nil
}

// OpenFirmwareWindow opens the firmware library, which is where a build's
// details are here.
func (c *classicUI) OpenFirmwareWindow(_, _, _ string) error {
	return c.ask("shell.view", map[string]any{"item": "library"})
}

// OpenPanel opens a panel where this window keeps it, or in a window of its
// own when asked for one. System's sections are parts of the main window, so
// one of those asked for in a window opens in place and says so.
func (c *classicUI) OpenPanel(name, whereTo string) error {
	to, ok := where(name)
	if !ok {
		return fmt.Errorf("no panel %q; panels.list names them", name)
	}
	if whereTo == "window" {
		if m, it, ok := itemOf(to); ok {
			return refused(c.b.OpenItem(m, it.ID, it.Name))
		}
		if tab, ok := strings.CutPrefix(to, "dock:"); ok {
			return refused(c.b.OpenDock(tab))
		}
		if to == "" {
			return refused(c.b.OpenMap())
		}
		c.b.app.Event.Emit("said", name+" opened in place: it is part of the main window rather than a panel of its own")
	}
	switch {
	case to == "":
		return c.ask("shell.view", map[string]any{"view": "field"})
	case strings.HasPrefix(to, "dock:"):
		return c.ask("shell.dock", map[string]any{"tab": strings.TrimPrefix(to, "dock:")})
	case strings.HasPrefix(to, "system:"):
		return c.ask("shell.system", map[string]any{"section": strings.TrimPrefix(to, "system:")})
	}
	return c.ask("shell.view", map[string]any{"item": to})
}

// refused is a window's answer as an error, or nil for one that opened.
func refused(r Result) error {
	if r.OK {
		return nil
	}
	return fmt.Errorf("%s", r.Said)
}

// itemOf is the mode an item sits in, for a panel's own window, which is
// addressed by both.
func itemOf(id string) (string, Item, bool) {
	for _, m := range modes {
		for _, g := range m.Groups {
			for _, it := range g.Items {
				if it.ID == id {
					return m.ID, it, true
				}
			}
		}
	}
	return "", Item{}, false
}

func (c *classicUI) ClosePanel(name string) error {
	if _, ok := where(name); !ok {
		return fmt.Errorf("no panel %q; panels.list names them", name)
	}
	return c.ask("shell.close", nil)
}

func (c *classicUI) ResetLayout() { _ = c.ask("shell.reset", nil) }

// CloseWindow closes a node's window by its node name or the window's own,
// or puts away the panel a classic script had popped out.
func (c *classicUI) CloseWindow(name string) error {
	if c.b.app != nil {
		names := []string{name, "node:" + name, "output:" + name, "bench-node:" + name, "bench-output:" + name}
		if to, ok := where(name); ok {
			names = append(names, to)
			if to == "" {
				names = append(names, "map:field")
			}
			if m, it, ok := itemOf(to); ok {
				names = append(names, "item:"+m+"/"+it.ID)
			}
		}
		for _, n := range names {
			if w, ok := c.b.app.Window.GetByName(n); ok {
				w.Close()
				return nil
			}
		}
	}
	return c.ClosePanel(name)
}

func (c *classicUI) Scale() float64 {
	c.b.shell.mu.Lock()
	defer c.b.shell.mu.Unlock()
	if c.b.shell.saw.Scale <= 0 {
		return 1
	}
	return c.b.shell.saw.Scale
}

func (c *classicUI) SetScale(v float64) {
	if c.ask("shell.scale", map[string]any{"scale": v}) == nil {
		c.settle(func(s ShellState) bool { return s.Scale == v })
	}
}

// settle waits a moment for the window to report a change it was asked for,
// so the verb answers with what is now on screen rather than what was
// before. A window that never reports it costs a quarter of a second.
func (c *classicUI) settle(done func(ShellState) bool) {
	for i := 0; i < 25; i++ {
		c.b.shell.mu.Lock()
		ok := done(c.b.shell.saw)
		c.b.shell.mu.Unlock()
		if ok {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Named arrangements: what the window showed, kept on disk by name.

func viewsFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "meshbench", "v3-views.json")
}

func readViews() map[string]ShellState {
	out := map[string]ShellState{}
	if raw, err := os.ReadFile(viewsFile()); err == nil {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func writeViews(v map[string]ShellState) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(viewsFile()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(viewsFile(), raw, 0o644)
}

func (c *classicUI) SaveView(name string) error {
	if name == "" {
		return fmt.Errorf("a saved view needs a name")
	}
	c.b.shell.mu.Lock()
	now := c.b.shell.saw
	c.b.shell.mu.Unlock()
	now.Windows = c.b.sideWindows()
	v := readViews()
	v[name] = now
	return writeViews(v)
}

func (c *classicUI) LoadView(name string) error {
	s, ok := readViews()[name]
	if !ok {
		return fmt.Errorf("no saved view %q; there is: %s", name, strings.Join(c.ListViews(), ", "))
	}
	if s.Windows != nil {
		c.b.arrangeWindows(s.Windows)
	}
	return c.ask("shell.arrange", s.arrangement())
}

// arrangement is what the window is asked to put back from a saved view.
func (s ShellState) arrangement() map[string]any {
	p := map[string]any{"mode": s.Mode, "item": s.Item, "lens": s.Lens,
		"dock": s.Dock, "guided": s.Guided, "scale": s.Scale, "sizes": s.Sizes, "docks": s.Docks}
	if s.Docking != nil {
		p["docking"] = *s.Docking
	}
	return p
}

func (c *classicUI) ListViews() []string {
	var out []string
	for n := range readViews() {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func (c *classicUI) DeleteView(name string) error {
	v := readViews()
	if _, ok := v[name]; !ok {
		return fmt.Errorf("no saved view %q", name)
	}
	delete(v, name)
	return writeViews(v)
}

// State is what the window says it shows.
func (c *classicUI) State() map[string]any {
	c.b.shell.mu.Lock()
	s := c.b.shell.saw
	c.b.shell.mu.Unlock()
	raw, _ := json.Marshal(s)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	return out
}
