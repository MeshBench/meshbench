// What each node is costing and doing.
//
// Two sources, and they answer different questions. The bridge's counters say
// what the firmware asked its radio - including how often the chip claimed the
// air was busy, which is the only way to tell a genuinely busy mesh from a
// radio that cries busy too readily. /proc says what the process costs, which
// is the question somebody asks when 154 of them are running and the machine
// has started swapping.
package session

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// cpuSampler turns cumulative CPU ticks into a share of one core.
//
// A rate needs two readings. Keeping the last one here rather than recomputing
// from process start means the number reflects what a node is doing now, not
// its average since boot - which for a node that was busy during a flood and
// is now idle are very different claims.
type cpuSampler struct {
	mu   sync.Mutex
	last map[int]cpuSample
}

type cpuSample struct {
	ticks uint64
	at    time.Time
}

func newCPUSampler() *cpuSampler { return &cpuSampler{last: map[int]cpuSample{}} }

// clockTicks is what /proc counts in. 100 on every Linux this runs on; read
// from the kernel would need cgo, and being wrong here scales every number by
// the same constant rather than changing which node is the expensive one.
const clockTicks = 100

// sample reads one process's cost. ok is false where this platform has no
// sampler, which is not the same as a process that costs nothing: a zero
// printed for both is a measurement nobody took.
func (c *cpuSampler) sample(pid int) (rssBytes int64, cpuPct float64, cpuMs int64, ok bool) {
	if !procSamplerWorks {
		return 0, 0, 0, false
	}
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, 0, 0, false
	}
	// The process name can contain spaces and brackets, so fields are counted
	// from the closing bracket rather than from the start.
	i := strings.LastIndexByte(string(b), ')')
	if i < 0 {
		return 0, 0, 0, false
	}
	f := strings.Fields(string(b)[i+1:])
	// After the name: state is f[0], so utime is field 14 overall = f[11].
	if len(f) < 22 {
		return 0, 0, 0, false
	}
	utime, _ := strconv.ParseUint(f[11], 10, 64)
	stime, _ := strconv.ParseUint(f[12], 10, 64)
	rssPages, _ := strconv.ParseInt(f[21], 10, 64)
	rssBytes = rssPages * int64(os.Getpagesize())

	now := time.Now()
	ticks := utime + stime
	c.mu.Lock()
	prev, seen := c.last[pid]
	c.last[pid] = cpuSample{ticks: ticks, at: now}
	c.mu.Unlock()
	cpuMs = int64(ticks) * 1000 / clockTicks
	if !seen {
		return rssBytes, 0, cpuMs, true
	}
	dt := now.Sub(prev.at).Seconds()
	if dt <= 0 || ticks < prev.ticks {
		return rssBytes, 0, cpuMs, true
	}
	return rssBytes, float64(ticks-prev.ticks) / clockTicks / dt * 100, cpuMs, true
}

// forget drops a process that has gone, so a long session does not accumulate
// a sample per node it has ever started.
func (c *cpuSampler) forget(live map[int]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for pid := range c.last {
		if !live[pid] {
			delete(c.last, pid)
		}
	}
}

// nodeStats collects a row per node.
//
// events is the tail the store already keeps, so last-sent and last-heard cost
// one pass over it rather than a second log kept per node - and they cannot
// disagree with the events table, which is the more useful property.
func (s *Sim) nodeStats(events []state.Event) []state.NodeStat {
	if s.liveEngine() == nil {
		return nil
	}
	if s.cpu == nil {
		s.cpu = newCPUSampler()
	}
	// Newest wins, so walk forwards and overwrite.
	type last struct {
		atMs uint32
		who  string
	}
	sent, heard := map[string]last{}, map[string]last{}
	for i := range events {
		e := &events[i]
		switch e.Kind {
		case "tx":
			sent[e.From] = last{atMs: e.AtMs, who: "flood"}
		case "rx":
			heard[e.To] = last{atMs: e.AtMs, who: e.From}
			sent[e.From] = last{atMs: e.AtMs, who: e.To}
		}
	}

	eng := s.liveEngine()
	nodes := eng.Nodes()
	// The counters come off the scoreboard rather than off the nodes, because
	// the scoreboard reads them under the engine's lock and this runs while a
	// run is stepping.
	counted := map[string]engine.Score{}
	for _, sc := range eng.Scoreboard() {
		counted[sc.Name] = sc
	}
	out := make([]state.NodeStat, 0, len(nodes))
	live := map[int]bool{}
	for _, n := range nodes {
		sc := counted[n.Spec().Name]
		st := state.NodeStat{Name: n.Spec().Name, Sent: sc.Sent, Heard: sc.Heard}
		st.State = s.stateOf(n.Spec().Name)
		// Down on purpose - stopped, or out of power - and staying down, which
		// a window has to know so it does not start it again behind the
		// reason it stopped.
		if st.State == "" && eng.FirmwareOf(n) == nil && eng.IsKeptDown(n.Spec().Name) {
			st.State = "stopped"
		}
		// By name, not by position. The engine keeps its own list and there
		// is nothing holding the two in the same order, so indexing one with
		// the other's subscript reads some other node's build - and a board
		// read off the wrong node is a Hardware tab that appears on a node
		// without one and is missing from the node that has it.
		if spec, ok := s.nodeByName(n.Spec().Name); ok {
			st.Firmware = spec.Firmware.Version
			st.Board = spec.Firmware.Board
		}
		// Read once: a build change can stop this node between two reads.
		fw := eng.FirmwareOf(n)
		if sw, ok := eng.StartedWith(n); ok && (sw.Version != st.Firmware || sw.Board != st.Board) {
			// An empty version is the default build, which is main.
			v := sw.Version
			if v == "" {
				v = "main"
			}
			st.RunningFirmware = Build{Version: v, Board: sw.Board}.Describe()
		}
		st.Unsaved, st.Lost = s.unsavedFor(st.Name, fw)
		if why, down := eng.StoppedAnswering(st.Name); down && fw != nil {
			// Still holding a process nobody can talk to. That is a stopped
			// node with a reason, and the next start replaces it.
			st.StoppedWhy = why
			if st.State == "" || st.State == "running" {
				st.State = "stopped"
			}
			st.Crash = s.crashOf(st.Name, fw.Backend)
			fw = nil
		}
		if fw != nil {
			st.Running = true
			st.Backend = fw.Backend.Kind()
			r := fw.Bridge.Stats()
			st.IRQReads, st.BusyReads = r.IRQReads, r.BusyReads
			st.BusyMs, st.Spurious = r.BusyMs, r.SpuriousUp
			st.IRQSuppressed, st.SuppressedReported = r.IRQSuppressed, r.SuppressedReported
			// The board's own screen, where it has one and has drawn. A board
			// with no display and one that has drawn nothing both leave this
			// nil - which of the two it is comes from the board's declaration,
			// not from here.
			if scr, ok := fw.Backend.(interface {
				Screen() (int, int, int, bool, []byte, bool)
			}); ok {
				if w, h, bpp, on, bits, have := scr.Screen(); have {
					st.Screen = &state.Screen{
						Width: w, Height: h, BPP: bpp, On: on, Bits: bits}
					// What says the picture changed, for an interface that
					// would otherwise repaint every pixel of it every frame.
					if sq, ok := fw.Backend.(interface{ ScreenSeq() uint64 }); ok {
						st.Screen.Seq = sq.ScreenSeq()
					}
				}
			}
			if lp, ok := fw.Backend.(interface {
				Lamps() (map[int]bool, map[int]int, bool)
			}); ok {
				if lit, changes, watched := lp.Lamps(); watched {
					st.Lamps = make(map[int]state.Lamp, len(lit))
					for pin, on := range lit {
						st.Lamps[pin] = state.Lamp{Lit: on, Changes: changes[pin]}
					}
				}
			}
			st.Radio = state.RadioState{
				Reported: r.Configured, GainReg: r.RxGainReg,
				Boosted: r.RxBoosted(), TxPowerDBm: r.TxPowerDBm,
				FemLive: r.FemEnabled, FemAtTx: uint8(r.FemAtTx),
				Mode: r.Mode, SF: r.SF, CR: r.CR,
				FreqHz: r.FreqHz, BandwidthHz: r.BandwidthHz,
				PreambleSyms: r.PreambleSyms,
				IRQMask:      r.IRQMask, IRQFlags: r.IRQFlags,
				ConsoleBaud: r.ConsoleBaud,
				DIO1Mask:    r.DIO1Mask, DIO1Reported: r.DIO1Reported,
				Lockstep: r.Lockstep, ClockBehind: r.ClockBehind(),
			}
			st.Radio.ClockRatio, st.Radio.ClockKnown = r.ClockRatio()
			if p, ok := fw.Backend.(interface{ PID() int }); ok {
				st.PID = p.PID()
			}
			st.Crash = s.crashOf(st.Name, fw.Backend)
		}
		if l, ok := sent[st.Name]; ok {
			st.LastSentMs, st.LastSentTo = l.atMs, l.who
		}
		if l, ok := heard[st.Name]; ok {
			st.LastHeardMs, st.LastHeardFrom = l.atMs, l.who
		}
		if st.PID > 0 {
			live[st.PID] = true
			var ok bool
			st.RSSBytes, st.CPUPct, st.CPUms, ok = s.cpu.sample(st.PID)
			st.CostMeasured = ok
		}
		out = append(out, st)
	}
	s.cpu.forget(live)
	return out
}

// stopNode shuts one node's firmware down, leaving the node in the scenario.
//
// Stopping is how a node is told to go away, not killed: dropping the bridge
// ends its read loop, it reports its final counters and exits. Those counters
// are usually the only evidence about a node that was misbehaving.
func (s *Sim) stopNode(name string) error { return stopNodeOn(s.eng, name) }

// stopNodeOn is stopNode on a given engine, for a worker that took the engine
// on the store's goroutine: reading s.eng from the worker raced every verb
// that replaces it, and a network closed mid-change left it nil between two
// reads, which was a crash.
func stopNodeOn(eng *engine.Engine, name string) error {
	if eng == nil {
		return ErrNoSimulation
	}
	n, ok := eng.NodeByName(name)
	if !ok {
		return noSuchNode(name)
	}
	fw := eng.Detach(n)
	if fw == nil {
		return fmt.Errorf("%s is not running firmware", name)
	}
	err := fw.Close()
	eng.KeepDown(name, true)
	return err
}

// startNode brings one node's firmware up again.
func (s *Sim) startNode(ctx context.Context, name string, seed uint64) error {
	return s.startNodeOn(ctx, s.eng, name, seed)
}

// startNodeOn is startNode on a given engine; see stopNodeOn.
func (s *Sim) startNodeOn(ctx context.Context, eng *engine.Engine, name string, seed uint64) error {
	if eng == nil {
		return ErrNoSimulation
	}
	n, ok := eng.NodeByName(name)
	if !ok {
		return noSuchNode(name)
	}
	eng.DetachStopped(name)
	if eng.FirmwareOf(n) != nil {
		return fmt.Errorf("%s is already running", name)
	}
	// A start already under way holds the engine while it asks this store
	// for things, and this runs on the store: waiting for the engine here
	// waited forever, and every verb after it with it.
	if s.starting.Load() {
		return fmt.Errorf("%s cannot start while the firmware is starting: ask again once it has", name)
	}
	// The whole-mesh attach's own path, narrowed to this node: the same
	// resolution and error handling, without starting anything else that
	// happens to be down - another node halfway through its own change of
	// build. Asked for by name, so no longer kept down.
	eng.KeepDown(name, false)
	return eng.AttachOne(ctx, seed, name)
}

// setFirmware changes which build a node will run next time it starts.
// Build is one firmware choice: a version, and where it came from.
//
// Board and Role travel with the version because a board image only means
// anything alongside them - "wadamesh" is not a build until it is wadamesh for
// a LilyGo_TDeck. Both empty is a host build, which is what every node had
// before board images could be chosen at all.
type Build struct {
	Version string
	Board   string
	Role    string
}

// Describe names a build the way somebody would say it aloud.
func (b Build) Describe() string {
	if b.Board == "" {
		return b.Version
	}
	return b.Version + " for " + b.Board
}

// refreshNodeBuild copies what a node is set to run back into the list the
// interface draws from.
//
// The two are separate on purpose - the scenario is what runs, the list is
// what is shown - but nothing was carrying a change from one to the other, so
// picking a build updated the table (which reads the live stats) and left the
// node's own window showing whatever it had been loaded with. Two views of one
// node disagreeing is worse than either being wrong.
// nodeByName is the session's copy of one node's specification.
func (s *Sim) nodeByName(name string) (scenario.Node, bool) {
	for i := range s.nodes {
		if s.nodes[i].Name == name {
			return s.nodes[i], true
		}
	}
	return scenario.Node{}, false
}

func (s *Sim) refreshNodeBuild(w *state.World, name string) {
	for i := range s.nodes {
		if s.nodes[i].Name != name {
			continue
		}
		for j := range w.Nodes {
			if w.Nodes[j].Name == name {
				w.Nodes[j].Firmware = s.nodes[i].Firmware.Version
				w.Nodes[j].Board = s.nodes[i].Firmware.Board
			}
		}
		return
	}
}

func (s *Sim) setFirmware(name string, b Build) error {
	for i := range s.nodes {
		if s.nodes[i].Name == name {
			fw := s.nodes[i].Firmware
			was := Build{Version: fw.Version, Board: fw.Board, Role: string(fw.Role)}
			if was.Version != "" && (was.Version != b.Version || was.Board != b.Board) {
				if s.before == nil {
					s.before = map[string]Build{}
				}
				s.before[name] = was
			}
			s.nodes[i].Firmware.Version = b.Version
			// Cleared rather than left alone when a host build is chosen: a
			// node that keeps a board from its last image would try to run the
			// new one under an emulator it was never built for.
			s.nodes[i].Firmware.Board = b.Board
			if b.Role != "" {
				s.nodes[i].Firmware.Role = scenario.Role(b.Role)
			}
			// The engine keeps its own copy; see Engine.PinFirmware.
			if s.eng != nil {
				s.eng.PinFirmware(name, b.Version)
				s.eng.PinBoard(name, b.Board, scenario.Role(b.Role))
			}
			return nil
		}
	}
	return noSuchNode(name)
}

// history is a bounded ring of samples per node, for the graphs.
//
// Kept in the session rather than the panel because a panel that owns its own
// history loses it when the panel is closed, popped into a window, or drawn by
// a second front end - and the first question after "which node" is usually
// "was it always like that".
const historyLen = 240

type nodeHistory struct {
	mu   sync.Mutex
	rss  map[string][]int64
	cpu  map[string][]float64
	sent map[string][]int
}

func newNodeHistory() *nodeHistory {
	return &nodeHistory{
		rss:  map[string][]int64{},
		cpu:  map[string][]float64{},
		sent: map[string][]int{},
	}
}

// record appends this sample and drops the oldest.
func (h *nodeHistory) record(stats []state.NodeStat) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range stats {
		h.rss[s.Name] = pushInt64(h.rss[s.Name], s.RSSBytes)
		h.cpu[s.Name] = pushFloat(h.cpu[s.Name], s.CPUPct)
		h.sent[s.Name] = pushInt(h.sent[s.Name], s.Sent)
	}
}

// seriesFor is what the graphs draw.
func (h *nodeHistory) seriesFor(name string) state.NodeSeries {
	h.mu.Lock()
	defer h.mu.Unlock()
	return state.NodeSeries{
		Name: name,
		RSS:  append([]int64(nil), h.rss[name]...),
		CPU:  append([]float64(nil), h.cpu[name]...),
		Sent: append([]int(nil), h.sent[name]...),
	}
}

func pushInt64(s []int64, v int64) []int64 {
	s = append(s, v)
	if len(s) > historyLen {
		s = s[len(s)-historyLen:]
	}
	return s
}

func pushFloat(s []float64, v float64) []float64 {
	s = append(s, v)
	if len(s) > historyLen {
		s = s[len(s)-historyLen:]
	}
	return s
}

func pushInt(s []int, v int) []int {
	s = append(s, v)
	if len(s) > historyLen {
		s = s[len(s)-historyLen:]
	}
	return s
}

// setState records what a node is doing between the states it rests in.
//
// Kept here rather than inferred from whether a process exists, because the
// interesting moments are the ones where it does not: a row that goes blank
// while its firmware is being changed looks exactly like a node that has died.
func (s *Sim) setState(name, what string) {
	// Locked, because Reflash writes this from a goroutine of its own while
	// the store goroutine reads it to answer nodes.stats. That is a concurrent
	// map read and write, which Go does not merely tolerate badly - it kills
	// the process, taking the whole workbench and every emulated node with it.
	// Reflashing two nodes and then asking what is running was enough.
	s.statesMu.Lock()
	defer s.statesMu.Unlock()
	if s.states == nil {
		s.states = map[string]string{}
	}
	if what == "" {
		delete(s.states, name)
		return
	}
	s.states[name] = what
}

// stateOf reads what a node is doing between the states it rests in.
func (s *Sim) stateOf(name string) string {
	s.statesMu.Lock()
	defer s.statesMu.Unlock()
	return s.states[name]
}

// How long a build change waits for a start of the whole mesh to finish
// before starting its own node: three minutes, which a large emulated mesh
// can take.
const (
	reflashWaitStep  = 250 * time.Millisecond
	reflashWaitSteps = 720
)

// Reflash stops a node, gives it a different build, and starts it again.
//
// The whole cycle, because firmware is chosen when a node launches: setting the
// version on a running node changes nothing until something else restarts it,
// and a control that appears to do nothing is one somebody presses twice.
//
// The build is recorded before it returns, and only the restart runs behind
// it. Recorded in the background, a node that had just been placed had no
// version for as long as its old build took to stop, and a run started in
// that moment was refused with "no version pinned": the Breadboard's T-Deck
// template pins and plays in one breath, and lost that race now and then.
func (s *Sim) Reflash(ctx context.Context, st *state.Store, name string, b Build, seed uint64) error {
	if err := s.setFirmware(name, b); err != nil {
		return err
	}
	// The engine this change is for, taken here on the store's goroutine.
	eng := s.eng
	go func() {
		announce := func(what string) {
			s.setState(name, what)
			_, _ = st.Do(ctx, "nodes.stats", nil)
		}
		announce("stopping")
		if err := stopNodeOn(eng, name); err != nil {
			// Not running is not a failure here: the point is to end up
			// running the requested build.
			_ = err
		}
		announce("starting")
		// A start of the whole mesh already under way refuses a single node,
		// and the change used to stop there: the node had been stopped, was
		// marked as down on purpose, and stayed "off: stopped, or out of
		// power" until somebody started it by hand. It waits its turn instead.
		for i := 0; s.starting.Load() && i < reflashWaitSteps; i++ {
			time.Sleep(reflashWaitStep)
		}
		if err := s.startNodeOn(ctx, eng, name, seed); err != nil {
			s.setState(name, "")
			// Not down on purpose: it was meant to come back up, so the next
			// Play or Start brings it, rather than treating it as switched off.
			if eng != nil {
				eng.KeepDown(name, false)
			}
			_, _ = st.Do(ctx, "node.reflash_failed", map[string]any{
				"node": name, "reason": fmt.Sprintf("%s did not start on %s: %v", name, b.Describe(), err)})
			return
		}
		s.setState(name, "")
		// The name as a field, not recovered from the sentence. It used to be
		// the first word of this message, which is the node's name only for a
		// node whose name has no space in it - so "GM0KVE KINROSS Repeater"
		// refreshed a node called "GM0KVE", which is nothing, and the node
		// list kept the build it had before.
		_, _ = st.Do(ctx, "node.reflashed", map[string]any{
			"node": name, "message": name + " now runs " + b.Describe()})
	}()
	return nil
}
