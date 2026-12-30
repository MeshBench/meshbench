package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Projects is what can be opened: the person's own saved networks and the
// ones shipped with MeshBench.
type Projects struct {
	Mine    []string `json:"mine"`
	Shipped []string `json:"shipped"`
	Dir     string   `json:"dir"`
	// Shown is Dir as a person reads it, with their own folder as ~.
	Shown string `json:"shown"`
}

// Projects lists what Open offers. With the bench closed it answers what it
// last read: nothing can be saved while it is closed, so the list has not
// moved, and opening a dialog should not start a session.
func (b *Bridge) Projects() Projects {
	if b.cur() == nil {
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.projects
	}
	r := b.call("project.list", nil)
	m, _ := r.Value.(map[string]any)
	out := Projects{}
	out.Dir, _ = m["dir"].(string)
	out.Shown = fromHome(out.Dir)
	shipped := map[string]bool{}
	for _, x := range anyStrings(m["fixtures"]) {
		out.Shipped = append(out.Shipped, x)
		shipped[x] = true
	}
	// A shipped network the person saved under its own name is still theirs.
	out.Mine = anyStrings(m["projects"])
	b.mu.Lock()
	b.projects = out
	b.mu.Unlock()
	return out
}

func anyStrings(v any) []string {
	if s, ok := v.([]string); ok {
		return s
	}
	a, _ := v.([]any)
	out := make([]string, 0, len(a))
	for _, x := range a {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// Open loads a network into this bench, booting a session for it first if
// the bench was closed.
func (b *Bridge) Open(name string) Result {
	if b.ensure() == nil {
		return Result{Said: "this bench cannot open a network"}
	}
	r := b.call("project.open", name)
	if r.OK {
		// A shipped network is named bare and is never written over, so
		// saving it asks for a name; a file opened by its path is saved
		// back under its own.
		own := ""
		if strings.Contains(name, "/") {
			own = strings.TrimSuffix(filepath.Base(name), ".json")
		}
		b.called(own)
	}
	return r
}

// called remembers the name the network now open is saved under.
func (b *Bridge) called(name string) {
	s := b.snap()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.name = name
	if s != nil {
		b.nameOf = s.Project
	}
}

// New starts an empty network on this bench.
func (b *Bridge) New() Result {
	if b.ensure() == nil {
		return Result{Said: "this bench cannot start a network"}
	}
	r := b.call("project.new", nil)
	b.called("")
	return r
}

// Save writes the network under its name, or under the one given. With no
// name and none remembered it answers Missing, and the window asks.
func (b *Bridge) Save(name string) Result {
	if b.cur() == nil {
		return Result{Said: "nothing is open on this bench"}
	}
	b.mu.Lock()
	if name == "" {
		name = b.name
	}
	b.mu.Unlock()
	if name == "" {
		return Result{Said: "needs a name", Missing: []string{"name"}}
	}
	r := b.call("project.save", map[string]any{"name": name})
	if r.OK {
		b.called(name)
		r.Said = "Saved as " + name
	}
	return r
}

// SaveTo writes the network to a file of the person's choosing, for when the
// usual folder will not take it. Saving goes there from then on only if it is
// opened from there: the network keeps the name it had.
func (b *Bridge) SaveTo(path string) Result {
	if b.cur() == nil {
		return Result{Said: "nothing is open on this bench"}
	}
	r := b.call("project.copy", map[string]any{"path": path})
	if r.OK {
		b.mu.Lock()
		b.dirty = false
		b.mu.Unlock()
		r.Said = "Saved as " + path
	}
	return r
}

// SaveRun files the counters as they stand under a name.
func (b *Bridge) SaveRun(name string) Result {
	if b.cur() == nil {
		return Result{Said: "nothing is open on this bench"}
	}
	return b.call("run.save", map[string]any{"name": name})
}

// RunTo runs until a simulated time, in seconds, and stops there. The mesh is
// brought up first, as play does, and the limit is set from where the clock
// is once it is: bringing firmware up takes no simulated time, but the clock
// may already be moving.
func (b *Bridge) RunTo(seconds float64) Result {
	l := b.cur()
	if l == nil {
		return Result{Said: "nothing is open on this bench"}
	}
	now := float64(0)
	if s := l.st.Snapshot(); s != nil {
		now = float64(s.NowMs) / 1000
	}
	if seconds <= now {
		return Result{Said: "that time has already passed"}
	}
	go func() {
		if err := l.sm.PlayWhenReady(b.ctx, l.st, 0, 0); err != nil {
			b.fail("Could not start: " + err.Error())
			return
		}
		at := float64(0)
		if s := l.st.Snapshot(); s != nil {
			at = float64(s.NowMs) / 1000
		}
		forMs, passed := runFor(seconds, at)
		if passed {
			b.call("sim.pause", nil)
			b.say("The clock passed " + clockText(seconds) + " while the mesh came up; stopped at " + clockText(at))
			return
		}
		if r := b.call("sim.run", map[string]any{"for_ms": forMs}); !r.OK {
			b.fail(r.Said)
		}
	}()
	return Result{OK: true, Said: "Bringing the mesh up, then running to " + clockText(seconds)}
}

// runFor is how long to run from at to reach target, or passed when a clock
// already moving got there while the mesh came up. Checked only before the
// mesh came up, the remainder could go negative, and sim.run takes anything
// not positive as its ten-second default: past the time asked for, not to it.
func runFor(target, at float64) (forMs float64, passed bool) {
	if at >= target {
		return 0, true
	}
	return (target - at) * 1000, false
}

// History is every command this bench's session has been driven with.
func (b *Bridge) History() Result {
	if b.cur() == nil {
		return Result{Said: "nothing is open on this bench"}
	}
	return b.call("session.journal", nil)
}

// Ask runs a verb that reads the machine or the session rather than acting
// on it - setup, downloads, updates, the GPU - including the ones the form
// list keeps back because nobody would pick them from it.
func (b *Bridge) Ask(verb string, params map[string]any) Result {
	if !asks[verb] {
		return Result{Said: verb + " is not one of the settings this screen reads"}
	}
	l := b.cur()
	if l == nil && b.spare != nil {
		l = b.spare()
	}
	if l == nil {
		return Result{Said: "Open a bench first: settings are read from a running session"}
	}
	return b.on(l, verb, params)
}

// asks are the settings screen's verbs, each a read with no params and a
// change with them.
var asks = map[string]bool{
	"run.needs": true, "session.status": true, "nodes.search": true, "view.list": true, "log.path": true, "project.copy": true,
	"setup.check": true, "resource.list": true, "resource.fetch": true, "resource.install": true, "resource.remove": true,
	"resource.licence": true, "update.status": true, "update.check": true, "update.download": true,
	"update.allow": true, "update.channel": true, "update.reveal": true, "update.notes": true,
	"gpu.state": true, "gpu.set": true, "emu.lockstep": true, "emu.esp32_half_speed": true, "sim.seed": true, "rf.excess_loss": true, "rf.realism": true,
	"rf.mode": true, "terrain.allow": true, "terrain.cache": true, "coverage.resolution": true, "coverage.fetch_ground": true,
	"sim.kind": true, "firmware.needed": true, "firmware.download": true, "firmware.set": true,
	"links.recompute": true, "terrain.ground": true, "map.basemap": true,
	"ui.scale": true, "environ.fetch": true, "environ.list": true, "plan.weak_points": true, "job.cancel": true, "firmware.state": true,
	"firmware.library": true, "firmware.rescan": true, "firmware.import": true, "firmware.delete": true,
	"firmware.details": true, "firmware.update": true, "node.linux": true, "board.matrix": true, "board.probe": true,
	"experiment.state": true, "nodes.scores": true, "firmware.sources": true, "firmware.source.names": true, "firmware.source.needs": true, "firmware.sources.check": true,
	"firmware.source.add": true, "firmware.source.edit": true, "firmware.source.remove": true, "firmware.builds": true,
	"firmware.source.fetch": true, "firmware.inspect": true, "firmware.import_many": true,
	"firmware.devices": true, "firmware.shelf": true, "firmware.fleet": true, "board.profiles": true, "node.set_firmware": true,
	"firmware.watch": true, "firmware.watching": true, "firmware.reload": true,
	"usb.state":        true,
	"firewall.state":   true,
	"usb.plug":         true,
	"usb.blank.boards": true,
	"usb.blank":        true,
	"usb.blank.state":  true,
	"usb.blank.finish": true,
	"board.reset":      true,
	"provisioning.get": true, "provisioning.set": true, "provisioning.apply": true,
	"sim.unverified_wiring": true, "events.keep": true, "terrain.cache_dir": true, "firmware.wipe": true,
}

func (b *Bridge) say(s string) {
	if b.app != nil {
		b.app.Event.Emit("said", s)
	}
}

// PageFailed records a part of the page that threw, in the session's log where
// an exported log carries it.
func (b *Bridge) PageFailed(what, why string) {
	if len(why) > 2000 {
		why = why[:2000]
	}
	b.warn("The " + what + " stopped working: " + why)
}

// fail is say for something that did not work, which the page keeps on screen
// until it is closed.
func (b *Bridge) fail(s string) {
	if b.app != nil {
		b.app.Event.Emit("failed", s)
	}
}

func clockText(s float64) string {
	t := int(s + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d", t/3600, t%3600/60, t%60)
}

// Startup is what the command line asked the window to open on.
type Startup struct {
	View string `json:"view"`
	Play bool   `json:"play"`
}

// Start answers the command line's choices, once the window is up to ask.
func (b *Bridge) Start() Startup { return b.start }

// Quit closes the application. Unless forced, it refuses while something
// would be lost and names it, so the window can ask about exactly that.
func (b *Bridge) Quit(force bool) Result {
	if !force && b.unsaved != nil {
		if names := b.unsaved(); len(names) > 0 {
			return Result{Said: "unsaved: " + strings.Join(names, ", "), Value: names}
		}
	}
	b.quitting.Store(true)
	if b.app != nil {
		go b.app.Quit()
	}
	return Result{OK: true}
}

// unsavedOf names the benches with changes a save would keep: the Field in
// front and any open behind it. Only Fields can be saved, so only Fields are
// asked about.
func unsavedOf(b *Bridge) []string {
	behind := b.unsavedParked()
	if !b.Dirty() {
		return behind
	}
	return append([]string{b.networkName()}, behind...)
}

// networkName is what the Field in front is called, saved or not.
func (b *Bridge) networkName() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	name := b.name
	if name == "" {
		name = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(b.view.Project), "fixture-"), ".json")
	}
	if name == "" || name == "." {
		name = "this network"
	}
	return name
}

// fromHome is a path with the user's own folder written as ~.
func fromHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return "~" + string(filepath.Separator) + rest
	}
	return path
}
