package main

// Bridge is the whole of MeshBench 3's back end: the same session the Gio
// workbench and headless mode build, through session.Boot, with a web view
// attached instead of a Gio window. It adds no verbs of its own. What it adds
// is the helping hand around them - a form filled from the selection, search
// in people's words, suggestions for a field - and a view of the snapshot
// trimmed to what the interface draws.

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// verbsJSON is docs/verbs.json, copied beside this file by `make verbs`
// because go:embed cannot reach outside the module.
//
//go:embed data/verbs.json
var verbsJSON []byte

type Param struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Primary  bool   `json:"primary"`
	What     string `json:"what"`
}

type Verb struct {
	Name     string         `json:"name"`
	What     string         `json:"what"`
	Params   []Param        `json:"params"`
	Example  map[string]any `json:"example"`
	Internal bool           `json:"internal"`
	Home     string         `json:"home"`
	Title    string         `json:"title"`
}

// Node is one node as the map and the inspector draw it.
type Node struct {
	Name     string   `json:"name"`
	Kind     string   `json:"kind"`
	Lat      float64  `json:"lat"`
	Lon      float64  `json:"lon"`
	Board    string   `json:"board"`
	Version  string   `json:"version"`
	Height   float64  `json:"height"`
	TxDBm    float64  `json:"tx"`
	Regions  []string `json:"regions"`
	Scope    string   `json:"scope"`
	State    string   `json:"state"`
	Backend  string   `json:"backend"`
	Hardware string   `json:"hardware"`
	Sent     int      `json:"sent"`
	Heard    int      `json:"heard"`
}

// View is the part of the snapshot the interface draws, sent whenever the
// snapshot moves on.
type View struct {
	Seq       uint64         `json:"seq"`
	NowMs     uint32         `json:"now"`
	Playing   bool           `json:"playing"`
	Speed     float64        `json:"speed"`
	Project   string         `json:"project"`
	Status    string         `json:"status"`
	Log       []string       `json:"log"`
	Nodes     []Node         `json:"nodes"`
	Links     [][6]float64   `json:"links"` // a, b, km, margin, a→b, b→a
	Trails    [][3]int       `json:"trails"`
	Jobs      []string       `json:"jobs"`
	Events    []Event        `json:"events"`
	Counts    map[string]int `json:"counts"`
	Calib     string         `json:"calib"`
	Comps     []Comp         `json:"comps"`
	Console   []string       `json:"console"`
	ConsoleOf string         `json:"consoleOf"`
	Exp       Exp            `json:"exp"`
	// Budgets are the two directions of the link last asked about, each a
	// row of named decibels.
	Budgets []map[string]any `json:"budgets"`
	// CovKey changes whenever a new coverage raster lands, so the map knows
	// to fetch it.
	CovKey string `json:"covKey"`
	// Packet is the transmission last opened, dissected, as the session
	// describes it; nil when none is open.
	Packet map[string]any `json:"packet"`
}

type Event struct {
	At     uint32  `json:"at"`
	Kind   string  `json:"kind"`
	From   string  `json:"from"`
	To     string  `json:"to"`
	SNR    float64 `json:"snr"`
	Class  string  `json:"class"`
	Detail string  `json:"detail"`
	Packet uint64  `json:"packet"`
}

// Exp is the A/B matrix as far as it has got: one summary per arm, and
// what it concluded or why it cannot yet.
type Exp struct {
	Arms    []map[string]any `json:"arms"`
	Cells   int              `json:"cells"`
	Verdict string           `json:"verdict"`
	Warning string           `json:"warning"`
}

// Comp is a companion session: the chat the phone app would show.
type Comp struct {
	Node      string `json:"node"`
	Connected bool   `json:"connected"`
	// Ready is the node having answered since it was connected, which is
	// what companion.send waits for.
	Ready    bool     `json:"ready"`
	Channels []string `json:"channels"`
	Scope    string   `json:"scope"`
	Msgs     []Msg    `json:"msgs"`
	Serving  string   `json:"serving"`
}

type Msg struct {
	From string  `json:"from"`
	Text string  `json:"text"`
	Mine bool    `json:"mine"`
	Ch   int     `json:"ch"`
	Hops int     `json:"hops"`
	SNR  float64 `json:"snr"`
	At   string  `json:"at"`
}

type Suggestion struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Why   string `json:"why"`
}

type Field struct {
	Param
	Value   string       `json:"value"`
	Source  string       `json:"source"` // your selection, current, remembered, example, ""
	Options []Suggestion `json:"options"`
}

type Hit struct {
	Kind  string `json:"kind"` // goal, verb, place
	ID    string `json:"id"`
	Title string `json:"title"`
	Where string `json:"where"`
	Why   string `json:"why"`
	Score int    `json:"-"`
	Mode  string `json:"mode"`
	Item  string `json:"item"`
}

type Context struct {
	Selected []string `json:"selected"`
	Mode     string   `json:"mode"`
}

type Result struct {
	OK      bool     `json:"ok"`
	Said    string   `json:"said"`
	Missing []string `json:"missing"`
	Value   any      `json:"value"`
}

type Bridge struct {
	ctx    context.Context
	st     *state.Store
	sm     *session.Sim
	app    *application.App
	verbs  []Verb
	byName map[string]*Verb

	mu      sync.Mutex
	view    View
	lastSeq uint64
	console string
	// outward rewrites the view before anyone sees it. The Breadboard uses
	// it to take back off the prefix its session's node names carry.
	outward func(*View)
}

var internalRE = regexp.MustCompile(`\.(set|failed|fetched|finished|built|published|started|progress|result|done|checked|staged|reflashed|reflash_failed|build_failed|probe_finished|cache_moved|shade_set|shade_failed|pair_set|profile_set|replies|detach)$`)

func NewBridge(ctx context.Context, st *state.Store, sm *session.Sim) *Bridge {
	b := &Bridge{ctx: ctx, st: st, sm: sm, byName: map[string]*Verb{}}
	var doc struct {
		Verbs map[string]struct {
			What    string  `json:"what"`
			Params  []Param `json:"params"`
			Example struct {
				Params json.RawMessage `json:"params"`
			} `json:"example"`
		} `json:"verbs"`
	}
	if err := json.Unmarshal(verbsJSON, &doc); err != nil {
		panic(err)
	}
	home := map[string]string{}
	for _, m := range modes {
		for _, g := range m.Groups {
			for _, it := range g.Items {
				for _, v := range it.Verbs {
					if _, ok := home[v]; !ok {
						home[v] = m.Name + " › " + it.Name
					}
				}
			}
		}
	}
	live := map[string]bool{}
	for _, v := range st.PublicVerbs() {
		live[v] = true
	}
	for name, v := range doc.Verbs {
		vb := Verb{Name: name, What: v.What, Params: v.Params, Example: exampleParams(v.Example.Params),
			Internal: st.IsInternal(name) || !live[name] || (internalRE.MatchString(name) && name != "sim.seed"),
			Home:     home[name], Title: title(name)}
		if vb.Home == "" {
			vb.Home = "System"
		}
		b.verbs = append(b.verbs, vb)
	}
	sort.Slice(b.verbs, func(i, j int) bool { return b.verbs[i].Name < b.verbs[j].Name })
	for i := range b.verbs {
		b.byName[b.verbs[i].Name] = &b.verbs[i]
	}
	return b
}

func title(v string) string {
	p := strings.SplitN(v, ".", 2)
	s := v
	if len(p) == 2 {
		s = strings.ReplaceAll(p[1], "_", " ") + " (" + p[0] + ")"
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (b *Bridge) setApp(a *application.App) { b.app = a }

// ---- read side ----

func (b *Bridge) Verbs() []Verb { return b.verbs }
func (b *Bridge) Modes() []Mode { return modes }
func (b *Bridge) Goals() []Goal { return goals }

// View is the latest picture of the session.
func (b *Bridge) View() View {
	b.refresh(true)
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.view
}

// WatchConsole picks the node whose firmware scrollback the view carries.
func (b *Bridge) WatchConsole(node string) Result {
	b.mu.Lock()
	b.console = node
	b.mu.Unlock()
	if node == "" {
		return Result{OK: true}
	}
	return b.call("node.console", map[string]any{"node": node})
}

// refresh rebuilds the view from the snapshot when it has moved on, and
// reports whether it did.
func (b *Bridge) refresh(force bool) bool {
	s := b.st.Snapshot()
	if s == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if !force && s.Seq == b.lastSeq {
		return false
	}
	b.lastSeq = s.Seq
	stats := map[string]state.NodeStat{}
	for _, x := range s.Stats {
		stats[x.Name] = x
	}
	v := View{Seq: s.Seq, NowMs: s.NowMs, Playing: s.Playing, Speed: s.RealtimeX, Project: s.Project,
		Status: s.Status, Log: s.Log, Counts: map[string]int{}}
	for _, n := range s.Nodes {
		st := stats[n.Name]
		// The snapshot's rows carry Running on every tick but State only
		// when nodes.stats is asked, so a blank State is read from Running.
		if st.State == "" && st.Backend != "" {
			st.State = "stopped"
			if st.Running {
				st.State = "running"
			}
		}
		v.Nodes = append(v.Nodes, Node{Name: n.Name, Kind: n.Kind, Lat: n.Lat, Lon: n.Lon, Board: n.Board,
			Version: n.Firmware, Height: n.HeightM, TxDBm: n.TxDBm, Regions: n.Regions, Scope: n.DefaultScope,
			State: st.State, Backend: st.Backend, Hardware: n.Hardware, Sent: st.Sent, Heard: st.Heard})
	}
	for _, l := range s.Links {
		if !l.Known || l.A >= len(s.Nodes) || l.B >= len(s.Nodes) {
			continue
		}
		a, c := s.Nodes[l.A], s.Nodes[l.B]
		v.Links = append(v.Links, [6]float64{float64(l.A), float64(l.B), km(a.Lat, a.Lon, c.Lat, c.Lon),
			round1(l.MarginDB), round1(l.AtoB), round1(l.BtoA)})
	}
	for _, t := range s.Trails {
		ok := 0
		if t.Delivered {
			ok = 1
		}
		v.Trails = append(v.Trails, [3]int{t.From, t.To, ok})
	}
	for _, j := range s.Jobs {
		v.Jobs = append(v.Jobs, fmt.Sprint(j))
	}
	from := len(s.Events) - 200
	if from < 0 {
		from = 0
	}
	for _, e := range s.Events[from:] {
		v.Events = append(v.Events, Event{e.AtMs, e.Kind, e.From, e.To, round1(e.SNRdB), e.Class, e.Detail, e.PacketID})
	}
	cj, _ := json.Marshal(s.Counts)
	_ = json.Unmarshal(cj, &v.Counts)
	if s.Calibrated {
		v.Calib = fmt.Sprintf("calibrated, %.1f dB excess loss", s.ExcessLossDB)
	} else {
		v.Calib = fmt.Sprintf("default model, %.1f dB excess loss", s.ExcessLossDB)
	}
	for _, c := range s.Companions {
		cp := Comp{Node: c.Node, Connected: c.Connected, Scope: c.Scope, Ready: c.Name != "" || c.Key != ""}
		if c.Serving.Addr != "" {
			cp.Serving = c.Serving.Kind + " " + c.Serving.Addr
		}
		for _, ch := range c.Channels {
			cp.Channels = append(cp.Channels, ch.Name)
		}
		for _, m := range c.Messages {
			ch := -1
			if m.Channel {
				ch = int(m.ChannelIdx)
			}
			cp.Msgs = append(cp.Msgs, Msg{m.From, m.Text, m.Mine, ch, m.Hops, round1(m.SNRdB), m.At.Format("15:04")})
		}
		v.Comps = append(v.Comps, cp)
	}
	if b.console != "" && s.ConsoleNode == b.console {
		v.Console, v.ConsoleOf = s.Console, s.ConsoleNode
	}
	if c := s.Coverage; c != nil {
		v.CovKey = fmt.Sprintf("%s %p", c.Node, c.Image)
	}
	if s.Packet != nil {
		pj, _ := json.Marshal(s.Packet)
		_ = json.Unmarshal(pj, &v.Packet)
	}
	bj, _ := json.Marshal(s.Budgets)
	_ = json.Unmarshal(bj, &v.Budgets)
	aj, _ := json.Marshal(s.Experiment)
	_ = json.Unmarshal(aj, &v.Exp.Arms)
	v.Exp.Cells, v.Exp.Verdict, v.Exp.Warning = len(s.ExperimentRuns), s.ExperimentVerdict, s.ExperimentWarning
	if b.outward != nil {
		b.outward(&v)
	}
	b.view = v
	return true
}

// pump pushes the view to the window whenever the session changes, at most
// eight times a second: a playing run publishes every tick, and the web view
// has no use for more frames than it can draw.
func (b *Bridge) pump() { b.pumpAs("view") }

// pumpAs is pump under a named event, so a second session's view does not
// land on the first one's listeners.
func (b *Bridge) pumpAs(topic string) {
	t := time.NewTicker(125 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-t.C:
			if b.app != nil && b.refresh(false) {
				b.mu.Lock()
				v := b.view
				b.mu.Unlock()
				b.app.Event.Emit(topic, v)
			}
		}
	}
}

func km(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371.0
	p1, p2 := lat1*math.Pi/180, lat2*math.Pi/180
	dp, dl := p2-p1, (lon2-lon1)*math.Pi/180
	h := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return round1(2 * r * math.Asin(math.Sqrt(h)))
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }
