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
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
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
	OK   bool   `json:"ok"`
	Said string `json:"said"`
	// Code is what kind of refusal it was, for the page to act on.
	Code    string   `json:"code"`
	Missing []string `json:"missing"`
	Value   any      `json:"value"`
}

type Bridge struct {
	// starting is a Play still bringing the mesh up, and stopStarting
	// cancels it: the button says so rather than offering Play again.
	starting     atomic.Bool
	stopStarting atomic.Pointer[context.CancelFunc]
	ctx          context.Context
	app          *application.App
	verbs        []Verb
	byName       map[string]*Verb

	// sess is the running session, nil once the bench is closed; boot makes
	// a new one when it is opened again, and socket is where it answers
	// scripts, if anywhere.
	smu    sync.RWMutex
	sess   *live
	bootMu sync.Mutex
	boot   func() (*state.Store, *session.Sim)
	socket string
	serve  bool

	start    Startup
	unsaved  func() []string
	quitting atomic.Bool
	recovery *recovery
	settled  chan struct{} // closed once the first network has opened

	mu                sync.Mutex
	view              View
	lastSeq           uint64
	sides             map[string]SideWindow // open beside the main one, by name
	dirty, staleLinks bool
	jseq              int64
	projects          Projects
	nameOf            string // the network b.name was given to: see called
	// spare is another bench's session, which settings are read through
	// while this one is closed.
	spare      func() *live
	name       string
	sentClosed bool
	// outward rewrites the view before anyone sees it. The Breadboard uses
	// it to take back off the prefix its session's node names carry.
	outward func(*View)
	// above is the keep-above preference the windows were last set to, so a
	// change made by ui.keep_above reaches the side windows already open.
	above bool
	// shell is what scripts can ask of the window itself, on the Field only.
	shell *shell
	// parked is the Fields open behind the one in front, oldest first, and
	// opened counts every session this bench has booted, for their order.
	parked []parked
	opened int
}

// catalogue reads the verbs from the documentation, checked against the
// ones a session actually answers. Every session answers the same verbs, so
// it is read once, from the first.
func (b *Bridge) catalogue(st *state.Store) {
	b.byName = map[string]*Verb{}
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
			Internal: st.IsInternal(name) || !live[name],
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
}

func title(v string) string {
	p := strings.SplitN(v, ".", 2)
	s := v
	if len(p) == 2 {
		s = strings.NewReplacer("_", " ", ".", " ").Replace(p[1]) + " (" + p[0] + ")"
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
	b.catchUp()
	b.refresh(true)
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.view
}

// Console is the end of a node's scrollback, or nothing for one with no
// firmware up. Each window asks for its own: carried in the view it was one
// node's for the whole app, so a second node's window emptied the first's.
func (b *Bridge) Console(node string) []string {
	r := b.call("console.read", map[string]any{"node": node})
	m, _ := r.Value.(map[string]any)
	tail, _ := m["tail"].([]string)
	return tail
}

// refresh rebuilds the view from the snapshot when it has moved on, and
// reports whether it did.
func (b *Bridge) refresh(force bool) bool {
	s := b.snap()
	b.mu.Lock()
	defer b.mu.Unlock()
	if s == nil {
		// A closed bench is said once, so the window can put its tab away.
		if b.sentClosed && !force {
			return false
		}
		b.view, b.sentClosed = View{Closed: true}, true
		return true
	}
	b.sentClosed = false
	if s.Project != b.nameOf {
		// A script opened another network. Keeping the last one's name would
		// have the next save write this one over it.
		b.name, b.nameOf = "", s.Project
	}
	same := b.view.Dirty == b.dirty && b.view.StaleLinks == b.staleLinks && b.view.Name == b.name &&
		b.view.Capture == s.CapturePath && b.view.Starting == (b.starting.Load() && !s.Playing)
	if !force && s.Seq == b.lastSeq && same {
		return false
	}
	b.lastSeq = s.Seq
	stats := map[string]state.NodeStat{}
	for _, x := range s.Stats {
		stats[x.Name] = x
	}
	v := View{Seq: s.Seq, NowMs: s.NowMs, Playing: s.Playing, Speed: s.RealtimeX, Project: s.Project,
		Status: s.Status, Log: s.Log, Counts: map[string]int{}, Dirty: b.dirty, Name: b.name,
		Factor: session.SpeedFactor(s.StepMs), Warnings: slices.Clone(s.Warnings), Session: b.frontID(),
		Undo: s.Undo, Redo: s.Redo, Area: areaBox(s.Areas), StaleLinks: b.staleLinks, RunUntil: float64(s.RunUntilMs) / 1000, Capture: s.CapturePath, Results: resultsOf(s.Results),
		Starting: b.starting.Load() && !s.Playing, Others: b.others(), Order: b.frontOrder(),
		Ground: s.Ground.State, GroundNote: s.Ground.Note, Buildings: s.RFEnvironment, RFMode: s.RFMode, EventTotal: s.EventTotal, KeepAbove: s.KeepAbove}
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
		if n.Selected {
			v.Selected = append(v.Selected, n.Name)
		}
		v.Nodes = append(v.Nodes, Node{Name: n.Name, StoppedWhy: st.StoppedWhy, Kind: n.Kind, Lat: n.Lat, Lon: n.Lon, Board: n.Board,
			Version: n.Firmware, Height: n.HeightM, TxDBm: n.TxDBm, Regions: n.Regions, Scope: n.DefaultScope,
			Running: st.RunningFirmware, Flashed: st.Flashed, USBPort: st.USBPort, Unsaved: st.Unsaved, Lost: st.Lost,
			State: st.State, Backend: st.Backend, Hardware: n.Hardware, Sent: st.Sent, Heard: st.Heard, LastHeard: st.LastHeardMs,
			Crash: crashOf(st.Crash)})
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
		v.Trails = append(v.Trails, [4]int{t.From, t.To, ok, int(t.AtMs)})
	}
	for _, j := range s.Jobs {
		if j.Finished {
			continue
		}
		line := j.What
		if j.Total > 0 {
			line += fmt.Sprintf(" %d%%", 100*j.Done/j.Total)
		}
		v.Jobs = append(v.Jobs, line)
	}
	from := len(s.Events) - 200
	if from < 0 {
		from = 0
	}
	for _, e := range s.Events[from:] {
		v.Events = append(v.Events, Event{e.AtMs, e.Kind, e.From, e.To, round1(e.SNRdB), e.Class, e.Detail, e.PacketID})
	}
	// The timeline's bars come from the whole tail the session keeps, not the
	// last 200 events: in a busy mesh those are a second of receptions, and a
	// timeline of a second shows nobody's pattern.
	for _, e := range s.Events {
		if e.Class == "sent" {
			v.Sends = append(v.Sends, Event{e.AtMs, e.Kind, e.From, e.To, 0, e.Class, e.Detail, e.PacketID})
		}
	}
	if len(v.Sends) > 400 {
		v.Sends = v.Sends[len(v.Sends)-400:]
	}
	recode(s.Counts, &v.Counts)
	if s.Calibrated {
		v.Calib = fmt.Sprintf("calibrated, %.1f dB excess loss", s.ExcessLossDB)
	} else {
		v.Calib = fmt.Sprintf("default model, %.1f dB excess loss", s.ExcessLossDB)
	}
	for _, c := range s.Companions {
		cp := Comp{Node: c.Node, Connected: c.Connected, Scope: c.Scope, Ready: c.Answering}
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
			cp.Msgs = append(cp.Msgs, Msg{From: m.From, Text: m.Text, Mine: m.Mine, Ch: ch, Hops: m.Hops,
				SNR: round1(m.SNRdB), At: m.At.UTC().Format("15:04"), To: m.To, Delivered: m.Delivered})
		}
		for _, ct := range c.Contacts {
			seen := ""
			if !ct.LastSeen.IsZero() {
				seen = ct.LastSeen.Format("15:04")
			}
			cp.Contacts = append(cp.Contacts, Contact{Name: ct.Name, Hops: ct.Hops, Seen: seen})
		}
		v.Comps = append(v.Comps, cp)
	}
	if c := s.Coverage; c != nil {
		v.CovKey = fmt.Sprintf("%s %p", c.Node, c.Image)
	}
	if s.Packet != nil {
		recode(s.Packet, &v.Packet)
	}
	recode(s.Budgets, &v.Budgets)
	for _, p := range s.PinnedLinks {
		v.Pinned = append(v.Pinned, Pin{A: p.A, B: p.B, LossDB: p.LossDB, Note: p.Note})
	}
	recode(s.Experiment, &v.Exp.Arms)
	v.Exp.Cells, v.Exp.Verdict, v.Exp.Warning = runsDone(s.ExperimentRuns), s.ExperimentVerdict, s.ExperimentWarning
	if b.outward != nil {
		b.outward(&v)
	}
	finite(&v)
	if b.app != nil && v.KeepAbove != b.above {
		b.above = v.KeepAbove
		go b.setAbove(v.KeepAbove)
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
	n := 0
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-t.C:
			// The journal is read twice a second: often enough that an
			// unsaved mark appears with the change, cheap beside the tick.
			if n++; n%4 == 0 {
				b.catchUp()
			}
			if b.app != nil && b.refresh(false) {
				b.mu.Lock()
				v := b.view
				b.mu.Unlock()
				b.app.Event.Emit(topic, v)
			}
		}
	}
}

// snap is the session's latest snapshot, or nil for a closed bench.
func (b *Bridge) snap() *state.Snapshot {
	if l := b.cur(); l != nil {
		return l.st.Snapshot()
	}
	return nil
}

func km(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371.0
	p1, p2 := lat1*math.Pi/180, lat2*math.Pi/180
	dp, dl := p2-p1, (lon2-lon1)*math.Pi/180
	h := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return round1(2 * r * math.Asin(math.Sqrt(h)))
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

// crashOf is a node's crash as the view carries it.
func crashOf(c *state.NodeCrash) *Crash {
	if c == nil {
		return nil
	}
	return &Crash{Count: c.Count, Last: c.Last, Reason: c.Reason, Quiet: c.Quiet, Before: c.Before}
}

// resultsOf carries recorded checks across to the view.
func resultsOf(rs []state.TestResult) []CheckResult {
	out := make([]CheckResult, len(rs))
	for i, r := range rs {
		out[i] = CheckResult{Name: r.Name, Pass: r.Pass, Want: r.Want, Got: r.Got, Note: r.Note, AtMs: r.AtMs}
	}
	return out
}
