package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// Breadboard is the no-map bench: a session of its own beside the Field's,
// so nothing done on the board touches the real network. Its nodes run real
// firmware like any other; what is different is that there is no geography.
// Every pair's path loss is pinned from the board, and a pair with no wire
// between them is pinned out of reach.
//
// It embeds a Bridge, so it answers View, Do, Form and the rest exactly as
// the Field does, against its own store.
type Breadboard struct {
	*Bridge

	syncMu sync.Mutex
	nodes  map[string]BoardNode
	losses map[string]float64

	drawingMu sync.Mutex
	drawing   string
}

// KeepDrawing holds the page's drawing of the board - where each part sits,
// the links as drawn, the instruments - for as long as the session lives.
// The page owns the drawing, so a page that reloads came back empty, and its
// first sync took every node off the session as though they had been
// removed by hand.
func (bb *Breadboard) KeepDrawing(body string) {
	bb.drawingMu.Lock()
	defer bb.drawingMu.Unlock()
	bb.drawing = body
}

// Drawing is the last drawing KeepDrawing was given, empty before any.
func (bb *Breadboard) Drawing() string {
	bb.drawingMu.Lock()
	defer bb.drawingMu.Unlock()
	return bb.drawing
}

// BoardNode is one part on the board, as the board knows it.
type BoardNode struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`  // r, c, s or o
	Build string `json:"build"` // a library version; empty takes the official one
	// Board is the hardware it runs on under emulation, as the board profile
	// names it; empty runs MeshCore built for this machine.
	Board string `json:"board,omitempty"`
	// Role is which of the board's images it runs, where a build has more than
	// one: a companion's for USB or for Bluetooth. Empty is the kind's own.
	Role string `json:"role,omitempty"`
	// Linux is the node's own command line and radio wiring, where its build
	// is a program for a Linux board; nil runs it as its build says.
	Linux *firmware.LinuxLaunch `json:"linux,omitempty"`
}

// BoardLink is one pair's loss, in dB. Pairs the board does not send are out
// of reach.
type BoardLink struct {
	A    string  `json:"a"`
	B    string  `json:"b"`
	Loss float64 `json:"loss"`
}

// boardPrefix keeps the board's node names apart from the Field's. A native
// node's storage is a directory named after the node, locked while it runs,
// and the root is one per process: a board node called West Lomond beside the
// Field's West Lomond would be refused its directory. The session sees the
// prefixed name; the board, and the person, never do.
const boardPrefix = "Board-"

// has is whether the session's side of the board has a node called name.
func (bb *Breadboard) has(name string) bool {
	bb.syncMu.Lock()
	defer bb.syncMu.Unlock()
	for n := range bb.nodes {
		if strings.EqualFold(n, name) {
			return true
		}
	}
	return false
}

// count is how many nodes the session's side of the board has.
func (bb *Breadboard) count() int {
	bb.syncMu.Lock()
	defer bb.syncMu.Unlock()
	return len(bb.nodes)
}

// isOpen is whether the board has a session running.
func (bb *Breadboard) isOpen() bool {
	bb.smu.RLock()
	defer bb.smu.RUnlock()
	return bb.sess != nil
}

func inward(name string) string { return boardPrefix + name }

func outwardName(name string) string { return strings.TrimPrefix(name, boardPrefix) }

// stripNames takes the prefix back off everything the view names.
func stripNames(v *View) {
	for i := range v.Nodes {
		v.Nodes[i].Name = outwardName(v.Nodes[i].Name)
	}
	for i := range v.Comps {
		v.Comps[i].Node = outwardName(v.Comps[i].Node)
		for j := range v.Comps[i].Contacts {
			v.Comps[i].Contacts[j].Name = outwardName(v.Comps[i].Contacts[j].Name)
		}
		for j := range v.Comps[i].Msgs {
			v.Comps[i].Msgs[j].From = outwardName(v.Comps[i].Msgs[j].From)
			v.Comps[i].Msgs[j].To = outwardName(v.Comps[i].Msgs[j].To)
		}
	}
	for i := range v.Events {
		v.Events[i].From, v.Events[i].To = outwardName(v.Events[i].From), outwardName(v.Events[i].To)
	}
	for i := range v.Sends {
		v.Sends[i].From, v.Sends[i].To = outwardName(v.Sends[i].From), outwardName(v.Sends[i].To)
	}
	// The snapshot's own slice, which this must not write to.
	v.Log = slices.Clone(v.Log)
	for i := range v.Log {
		v.Log[i] = strings.ReplaceAll(v.Log[i], boardPrefix, "")
	}
	// Its own map, made afresh for this view by recode.
	if v.Packet != nil {
		stripValue(v.Packet)
	}
	for i := range v.Nodes {
		v.Nodes[i].StoppedWhy = strings.ReplaceAll(v.Nodes[i].StoppedWhy, boardPrefix, "")
	}
	for i := range v.Warnings {
		v.Warnings[i].Text = strings.ReplaceAll(v.Warnings[i].Text, boardPrefix, "")
	}
	v.Status = strings.ReplaceAll(v.Status, boardPrefix, "")
	// The snapshot's own slice, which this must not write to.
	v.Log = slices.Clone(v.Log)
	for i := range v.Log {
		v.Log[i] = strings.ReplaceAll(v.Log[i], boardPrefix, "")
	}
}

// outOfReach is a loss no LoRa link closes across, for pairs with no wire.
const outOfReach = 200

// spacingDeg is how far apart the parts are placed. Their position decides
// nothing - every pair is pinned - but nodes in one spot would be a network
// nobody could draw.
const spacingDeg = 0.02

// NewBreadboard makes a board with no session yet. The verb catalogue is
// the Field's, since every session answers the same verbs.
func NewBreadboard(ctx context.Context, field *Bridge, boot func() (*state.Store, *session.Sim)) *Breadboard {
	b := &Bridge{ctx: ctx, boot: boot, verbs: field.verbs, byName: field.byName, outward: stripNames}
	return &Breadboard{nodes: map[string]BoardNode{}, losses: map[string]float64{}, Bridge: b}
}

// start boots the board's session on first use: most people never open a
// Breadboard, and a session is a store, a simulator and a goroutine.
func (bb *Breadboard) start() *live {
	if l := bb.cur(); l != nil {
		return l
	}
	l := bb.Bridge.ensure()
	l.sm.PartsWait()
	_, _ = l.st.Do(bb.ctx, "project.new", nil)
	bb.nodes, bb.losses = map[string]BoardNode{}, map[string]float64{}
	return l
}

var kinds = map[string]string{"r": "simple-repeater", "c": "companion", "s": "room-server", "o": "sdr-observer"}

// boardRole is the role a board image is published under, which an emulated
// node needs to find its image: a host build is one program per role, an image
// is not.
var boardRole = map[string]string{"r": "simple_repeater", "c": "companion_radio", "s": "simple_room_server"}

// officialBuild is what a part runs when the page sent no build: the newest
// meshcore-native release when this was written. The page normally sends one,
// the newest the firmware library lists.
var officialBuild = map[string]string{"r": "repeater-v1.19.0", "c": "companion-v1.19.0", "s": "room-server-v1.19.0"}

// Sync makes the session match the board: parts added or taken away, builds
// changed, and every pair's loss. Only what changed is sent, because each
// pin rebuilds the engine.
func (bb *Breadboard) Sync(nodes []BoardNode, links []BoardLink) Result {
	bb.syncMu.Lock()
	defer bb.syncMu.Unlock()
	l := bb.start()
	want := map[string]BoardNode{}
	for _, n := range nodes {
		if n.Build == "" {
			n.Build = officialBuild[n.Kind]
		}
		want[n.Name] = n
	}
	var said []string
	deleted := 0
	for name := range bb.nodes {
		if _, ok := want[name]; !ok {
			if r := bb.call("nodes.delete", map[string]any{"node": inward(name)}); !r.OK {
				return r
			}
			delete(bb.nodes, name)
			deleted++
			for k := range bb.losses {
				if a, b := splitKey(k); a == name || b == name {
					delete(bb.losses, k)
				}
			}
		}
	}
	for i, n := range nodes {
		n = want[n.Name]
		have, ok := bb.nodes[n.Name]
		if !ok {
			lat, lon := gridSpot(i)
			if r := bb.call("nodes.place", map[string]any{"name": inward(n.Name), "lat": lat, "lon": lon, "kind": kinds[n.Kind]}); !r.OK {
				return r
			}
			// Recorded as soon as it is placed, with no build yet: recorded
			// only once its build was pinned, a pin that failed left it
			// unrecorded, and every later sync placed it again and was refused
			// with "there is already a node called" until the board closed.
			have, ok = BoardNode{Name: n.Name, Kind: n.Kind}, true
			bb.nodes[n.Name] = have
			// A part put on a bench is a board fresh from the box. Node
			// storage is kept by name, so every bench's "Companion A" used to
			// share one, and a new bench booted holding contacts, routes and
			// advert times from an old one. Each run starts the clock at the
			// same instant, so the remembered adverts read as newer than any
			// sent now: MeshCore drops those as replays, contacts never
			// refreshed, and messages went by routes from another bench.
			if r := bb.call("node.wipe", map[string]any{"node": inward(n.Name)}); !r.OK {
				// Taken off again, so the next try places it and clears it:
				// left on, it would boot holding another bench's settings.
				bb.call("nodes.delete", map[string]any{"node": inward(n.Name)})
				delete(bb.nodes, n.Name)
				return r
			}
		}
		changed, r := bb.build(&n, have)
		if !r.OK {
			return r
		}
		if changed {
			said = append(said, n.Name+" on "+describe(n))
		}
		bb.nodes[n.Name] = n
	}
	loss := map[string]float64{}
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)
	for i := range names {
		for j := i + 1; j < len(names); j++ {
			loss[key(names[i], names[j])] = outOfReach
		}
	}
	for _, l := range links {
		if _, ok := want[l.A]; ok {
			if _, ok := want[l.B]; ok && l.A != l.B {
				loss[key(l.A, l.B)] = math.Round(l.Loss*10) / 10
			}
		}
	}
	playing := false
	if snap := l.st.Snapshot(); snap != nil {
		playing = snap.Playing
	}
	pinned := 0
	for k, v := range loss {
		if old, ok := bb.losses[k]; ok && old == v {
			continue
		}
		a, b := splitKey(k)
		if r := bb.call("link.pin", map[string]any{"a": inward(a), "b": inward(b), "loss_db": v, "note": "breadboard"}); !r.OK {
			return r
		}
		bb.losses[k] = v
		pinned++
	}
	// A part taken away or a build changed takes firmware down; a board that
	// was running is brought back up, so removing a part reads as that rather
	// than as switching the bench off. A link changes in place and stops
	// nothing, so it is not a reason to restart anything.
	if playing && (len(said) > 0 || deleted > 0) {
		// Refused while the clock still runs is a part waiting for its build,
		// which the page offers.
		if err := l.sm.PlayWhenReady(bb.ctx, l.st, 0, 0); err != nil && !bb.Bridge.Playing() {
			return Result{Said: err.Error()}
		}
	}
	out := fmt.Sprintf("Breadboard: %d parts", len(want))
	if pinned > 0 {
		out += fmt.Sprintf(", %d links set", pinned)
	}
	if len(said) > 0 {
		out += "; " + fmt.Sprint(said)
	}
	// Taking a part away still rebuilds the run, which restarts every node:
	// said, so settings that were never saved are not lost without a word.
	if deleted > 0 && playing {
		out += "; taking a part away restarted the bench, so settings not saved on a node were lost"
	}
	return Result{OK: true, Said: out}
}

// describe is a node's build as the status line says it.
func describe(n BoardNode) string {
	if n.Board == "" {
		return n.Build
	}
	return n.Build + " on an emulated " + n.Board
}

func gridSpot(i int) (float64, float64) {
	return 56.0 + float64(i/6)*spacingDeg, -3.0 + float64(i%6)*spacingDeg
}

func key(a, b string) string {
	if b < a {
		a, b = b, a
	}
	return a + "\x00" + b
}

func splitKey(k string) (string, string) {
	for i := range k {
		if k[i] == 0 {
			return k[:i], k[i+1:]
		}
	}
	return k, ""
}

// View answers the board's picture, starting its session if need be.
func (bb *Breadboard) View() View {
	bb.up()
	return bb.Bridge.View()
}

// Do runs a verb on the board's session.
func (bb *Breadboard) Do(verb string, params map[string]string) Result {
	bb.up()
	in := make(map[string]string, len(params))
	for k, v := range params {
		if nodeParam(verb, k) && v != "" {
			parts := strings.Split(v, ",")
			for i := range parts {
				parts[i] = inward(strings.TrimSpace(parts[i]))
			}
			v = strings.Join(parts, ",")
		}
		in[k] = v
	}
	if verb == "console.cli" {
		in["command"] = bb.inwardCommand(in["command"])
	}
	r := bb.Bridge.Do(verb, in)
	r.Said = strings.ReplaceAll(r.Said, boardPrefix, "")
	r.Value = stripValue(r.Value)
	return r
}

// contactCommands are meshcore-cli's commands whose first word is a contact,
// by both the names each goes by.
var contactCommands = map[string]bool{
	"msg": true, "m": true, "login": true, "l": true,
	"req_status": true, "rs": true, "cmd": true, "c": true,
}

// inwardCommand names a contact in a typed command the way the session knows
// it. The contact list shows Bob, so "msg Bob hello" has to reach Bob; a word
// that names nothing on the board, a key among them, goes as it was typed.
func (bb *Breadboard) inwardCommand(line string) string {
	head, rest, ok := strings.Cut(strings.TrimSpace(line), " ")
	if !ok || !contactCommands[head] {
		return line
	}
	who, text, more := strings.Cut(strings.TrimLeft(rest, " "), " ")
	if !bb.has(who) {
		return line
	}
	out := head + " " + inward(who)
	if more {
		out += " " + text
	}
	return out
}

// Ask is Do for a question with more than text in its parameters. It names no
// node: what it answers has the names the person gave.
func (bb *Breadboard) Ask(verb string, params map[string]any) Result {
	bb.up()
	r := bb.Bridge.Ask(verb, params)
	r.Said = strings.ReplaceAll(r.Said, boardPrefix, "")
	r.Value = stripValue(r.Value)
	return r
}

// stripValue takes the prefix off every string in a verb's answer, so a
// node's name in it is the one the person gave.
func stripValue(v any) any {
	switch x := v.(type) {
	case string:
		// A file the session wrote is where it is: the node's directory
		// carries the prefixed name, and a path with it taken out names a
		// file nobody wrote - which is how a board's screen never arrived.
		if filepath.IsAbs(x) {
			return x
		}
		return strings.ReplaceAll(x, boardPrefix, "")
	case map[string]any:
		for k, e := range x {
			x[k] = stripValue(e)
		}
	case []any:
		for i, e := range x {
			x[i] = stripValue(e)
		}
	default:
		if v == nil {
			return nil
		}
		// A typed answer is read back as plain JSON values, so the walk
		// above can reach its names.
		raw, err := json.Marshal(v)
		var plain any
		if err != nil || json.Unmarshal(raw, &plain) != nil {
			return v
		}
		if _, scalar := plain.(map[string]any); !scalar {
			if _, list := plain.([]any); !list {
				return plain
			}
		}
		return stripValue(plain)
	}
	return v
}

// up starts the board's session under the sync lock; every method that
// reaches the store goes through it, because the store does not exist until
// the board is first used.
func (bb *Breadboard) up() {
	bb.syncMu.Lock()
	bb.start()
	bb.syncMu.Unlock()
}

// Console is a board node's scrollback, by the name the board shows.
func (bb *Breadboard) Console(node string) []string {
	bb.up()
	return bb.Bridge.Console(inward(node))
}

// Playing reports whether the board's run is advancing.
func (bb *Breadboard) Playing() bool {
	bb.up()
	return bb.Bridge.Playing()
}

// Coverage has no meaning on a board with no ground; it is always empty.
func (bb *Breadboard) Coverage() Raster { return Raster{} }

// Close takes the board's firmware down and lets its session go; the next
// use of the board starts a new, empty one.
func (bb *Breadboard) Close() Result {
	bb.syncMu.Lock()
	defer bb.syncMu.Unlock()
	return bb.Bridge.Close()
}
