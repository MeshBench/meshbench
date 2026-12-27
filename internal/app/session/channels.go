// What each thing in a session can report, as channels anything can read.
//
// A channel is one reading - a node's current, its battery's charge, the
// packets it heard in the last minute - with a name, a unit and the thing that
// publishes it. Each domain registers an adapter for the things it owns, and
// node.channels asks all of them. A recorder, a script or a test reads the same
// figures the same way, and a new kind of thing is one more adapter rather
// than a change to everything that reads.
package session

import (
	"sort"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Reading is one channel and its value now. Has is false where the thing
// publishes the channel but has nothing yet, such as a rate with one sample.
type Reading struct {
	ID    string  `json:"id"`
	Thing string  `json:"thing"`
	Label string  `json:"label"`
	Unit  string  `json:"unit"`
	Part  bool    `json:"part,omitempty"` // one share of the node's current
	Note  string  `json:"note,omitempty"` // what a short label leaves out, for a tip
	Text  string  `json:"text,omitempty"` // a state in words, which a chart cannot draw
	Value float64 `json:"value"`
	Has   bool    `json:"has"`
}

// ChannelSource is an adapter: what one kind of thing on this node reports.
// It runs on the store's goroutine.
type ChannelSource func(w *state.World, n scenario.Node) []Reading

// AddChannels registers an adapter. Called by a domain as it registers.
func (s *Sim) AddChannels(src ChannelSource) { s.channelSources = append(s.channelSources, src) }

func registerChannels(st *state.Store, s *Sim) {
	s.AddChannels(s.trafficChannels)
	s.AddChannels(s.receptionChannels)
	s.AddChannels(s.firmwareChannels)
	st.Handle("node.channels", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "node")
		for _, n := range s.nodes {
			if n.Name != name {
				continue
			}
			var out []Reading
			for _, src := range s.channelSources {
				out = append(out, src(w, n)...)
			}
			return map[string]any{"node": name, "at_ms": w.NowMs, "channels": out}, nil
		}
		return nil, NoSuchNode(name)
	})
	st.Handle("node.heard", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "node")
		if _, ok := s.nodeByName(name); !ok {
			return nil, NoSuchNode(name)
		}
		out := []map[string]any{}
		for _, h := range s.liveEngine().NodeHeard(name) {
			out = append(out, map[string]any{"at_ms": h.AtMs, "from": h.From, "snr_db": h.SNRdB, "decoded": h.Decoded, "why": string(h.Class)})
		}
		return map[string]any{"node": name, "at_ms": w.NowMs, "frames": out}, nil
	})
}

// trafficChannels is a node's traffic from the run's scoreboard: totals, and
// the last minute of run time as a rate.
func (s *Sim) trafficChannels(w *state.World, n scenario.Node) []Reading {
	var sc state.Score
	for _, x := range w.Scores {
		if x.Name == n.Name {
			sc = x
		}
	}
	t := float64(w.NowMs)
	r := func(key, label, unit, note string, v float64) Reading {
		return Reading{ID: n.Name + "|" + key, Thing: n.Name, Label: label, Unit: unit, Note: note, Value: v, Has: true}
	}
	perMin := func(key, label, note string, c float64) Reading {
		v, ok := s.window(n.Name+"|"+key).Rate(t, c, 60000)
		x := r(key, label, "/min", note, v*60000)
		x.Has = ok
		return x
	}
	return []Reading{
		r("sent", "Sent", "packets", "Packets it has sent this run", float64(sc.Sent)),
		r("heard", "Heard", "packets", "Packets it has heard this run", float64(sc.Heard)),
		perMin("sent_rate", "Sent rate", "Packets sent over the last minute of the run", float64(sc.Sent)),
		perMin("heard_rate", "Heard rate", "Packets heard over the last minute of the run", float64(sc.Heard)),
		r("duty_pct", "Airtime", "%", "Share of the run it has spent transmitting", sc.DutyCyclePct),
		r("delivered", "Reached new", "receptions", "Times a node heard a message from it for the first time", float64(sc.UniqueDelivery)),
		r("redundant", "Reached again", "receptions", "Times a node heard a message from it it already had: airtime that reached nobody new", float64(sc.RedundantRelay)),
	}
}

// Window keeps a running total's recent history, so its rate over a stretch
// of time is the same whoever asks and however often.
type Window struct{ t, v []float64 }

// Rate adds the total v at time t and answers its change per unit of time
// over the last span, or over as much as there is. A time that went back is a
// new run and a total that went back is a node that restarted, and either
// starts the history again; ok is false until there are two
// points apart in time.
func (h *Window) Rate(t, v, span float64) (rate float64, ok bool) {
	if n := len(h.t); n > 0 && (t < h.t[n-1] || v < h.v[n-1]) {
		h.t, h.v = h.t[:0], h.v[:0]
	}
	if n := len(h.t); n == 0 || t > h.t[n-1] {
		h.t, h.v = append(h.t, t), append(h.v, v)
	}
	// Keep one point at or before the start of the span, so the rate always
	// covers the whole span once there is that much history.
	cut := sort.SearchFloat64s(h.t, t-span)
	if cut > 0 {
		h.t, h.v = h.t[cut-1:], h.v[cut-1:]
	}
	if len(h.t) < 2 || h.t[len(h.t)-1] == h.t[0] {
		return 0, false
	}
	return (h.v[len(h.v)-1] - h.v[0]) / (h.t[len(h.t)-1] - h.t[0]), true
}

// window is the history kept under one key, made on first use.
func (s *Sim) window(key string) *Window {
	if s.windows == nil {
		s.windows = map[string]*Window{}
	}
	if s.windows[key] == nil {
		s.windows[key] = &Window{}
	}
	return s.windows[key]
}

// RateOf is window's Rate for a domain: the change per millisecond of a total
// kept under key, over the last span of milliseconds.
func (s *Sim) RateOf(key string, t, v, span float64) (float64, bool) {
	return s.window(key).Rate(t, v, span)
}
