// The per-tick readouts, off the per-tick path.
//
// Everything here re-describes the run for the interface: the event tail,
// the per-node table, trails, scores. None of it steers the simulation, so
// none of it belongs on every engine step - the tick paces the engine's
// clock, and time spent here was simulated time not passing.
package session

import (
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// readoutTail is how many of the most recent events the tables show.
const readoutTail = 2000

// paceSample is one (wall, simulated) moment; the ring holds the last two
// seconds or so, and the ratio of the spans is the truth the transport
// shows: how fast the run is actually going against the wall.
type paceSample struct {
	wall  time.Time
	simMs uint32
}

func (s *Sim) measurePace(w *state.World) {
	now := time.Now()
	s.pace = append(s.pace, paceSample{wall: now, simMs: w.NowMs})
	for len(s.pace) > 1 && now.Sub(s.pace[0].wall) > 2*time.Second {
		s.pace = s.pace[1:]
	}
	if !w.Playing || len(s.pace) < 2 {
		w.RealtimeX = 0
		return
	}
	first := s.pace[0]
	wallMs := float64(now.Sub(first.wall).Milliseconds())
	if wallMs <= 0 {
		return
	}
	w.RealtimeX = float64(w.NowMs-first.simMs) / wallMs
}

func (s *Sim) refreshReadouts(w *state.World) {
	s.measurePace(w)
	// Trails point at nodes by their place in the list as it is now. An
	// index taken when the network was opened missed every node added since
	// - every node on a breadboard - so their transmissions never drew, and
	// after a removal it pointed trails at the wrong nodes.
	index := make(map[string]int, len(w.Nodes))
	for i, n := range w.Nodes {
		index[n.Name] = i
	}
	// Trails from the last few seconds of simulated time. Recomputed from
	// the event log rather than accumulated, so a seek backwards or a
	// rebuilt engine cannot leave a trail on the map for a transmission
	// that is no longer in the run.
	const trailWindowMs = 4000
	from := uint32(0)
	if w.NowMs > trailWindowMs {
		from = w.NowMs - trailWindowMs
	}
	w.Trails = s.trailsSince(from, index)
	s.refreshOpenPacket(w)
	s.refreshCompanions(w)
	w.Events, w.EventTotal = s.eventTail(readoutTail)
	w.Counts = s.eventCounts()
	w.Scores = s.scores()
	s.marks.record(w.NowMs, w.Scores)
	w.Stats = s.nodeStats(w.Events)
	s.syncRegions(w)
	if s.history == nil {
		s.history = newNodeHistory()
	}
	s.history.record(w.Stats)
	for i := range w.Nodes {
		if w.Nodes[i].Selected {
			w.Series = s.history.seriesFor(w.Nodes[i].Name)
			break
		}
	}
}

// syncRegions re-projects the scenario's regions and default scope onto the
// snapshot rows, the way the scores and trails above are re-projected from the
// engine.
//
// The scenario is authoritative: it is what nodes.regions and infer.apply
// write and what the firmware was provisioned from, so a mesh that relays
// scoped traffic holds its regions there. The row is a published copy, and a
// change applied while the mesh runs reaches the scenario but was seen to be
// lost from the row - nodes.list, the one place the manual says regions can be
// read, then answered "no regions" on a mesh where every node held one. Copied
// here every readout, the row cannot drift from the scenario for longer than a
// readout, whatever rebuilt it.
func (s *Sim) syncRegions(w *state.World) {
	if len(s.nodes) == 0 || len(w.Nodes) == 0 {
		return
	}
	byName := make(map[string]int, len(w.Nodes))
	for i := range w.Nodes {
		byName[w.Nodes[i].Name] = i
	}
	for i := range s.nodes {
		if j, ok := byName[s.nodes[i].Name]; ok {
			w.Nodes[j].Regions = s.nodes[i].Regions
			w.Nodes[j].DefaultScope = s.nodes[i].DefaultScope
		}
	}
}
