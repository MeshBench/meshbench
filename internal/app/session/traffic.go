// The real network's own traffic, carried by an imported network.
//
// Each flood is handed to the first repeater here that carried it, whose
// firmware forwards it by its own rules. A directed packet names real path
// hashes no node here has, so each repeater on its route is made to send it.
package session

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/world/provider"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// maxTrafficHours is the longest stretch read.
const maxTrafficHours = 24

type trafficFrame struct {
	atMs  uint32
	node  string
	bytes []byte
	sent  bool
}

// networkTraffic is a stretch of real traffic and how far it has got.
type networkTraffic struct {
	url     string
	hours   float64
	frames  []trafficFrame
	nodes   int
	next    int
	lastMs  uint32
	reading bool
	failed  string
	// gen tells a read that was stopped or replaced from the current one.
	gen uint64
}

type trafficRead struct {
	gen    uint64
	since  time.Time
	frames []provider.CarriedFrame
	err    error
}

func registerTrafficVerbs(st *state.Store, s *Sim) {
	st.Handle("traffic.fetch", func(w *state.World, p any) (any, error) {
		url := primaryString(p, "url")
		if url == "" && s.imp != nil && s.imp.kind == importCoreScope {
			url = s.imp.url
		}
		if url == "" {
			return nil, badParams("traffic.fetch: url is the CoreScope site to read, like https://corescope.example.net")
		}
		url, err := WebAddress(url)
		if err != nil {
			return nil, err
		}
		hours := 6.0
		if v, ok := namedNum(p, "hours"); ok {
			hours = v
		}
		if hours <= 0 || hours > maxTrafficHours {
			return nil, badParams("traffic.fetch: hours is more than 0 and at most %d", maxTrafficHours)
		}
		if s.traffic.reading {
			return nil, fmt.Errorf("already reading the traffic; wait for it, or traffic.stop")
		}
		ours := map[string]bool{}
		for k := range trafficKeys(s.nodes) {
			ours[k] = true
		}
		if len(ours) == 0 {
			return nil, fmt.Errorf("no node here came from a real network; import one first")
		}
		gen := s.traffic.gen + 1
		s.traffic = networkTraffic{url: url, hours: hours, reading: true, gen: gen}
		startReplayJob(w, "traffic", "reading the network's traffic")
		until := time.Now()
		since := until.Add(-time.Duration(hours * float64(time.Hour)))
		go func() {
			frames, err := (&provider.CoreScope{BaseURL: url}).Traffic(context.Background(), since, until, ours, func(done, total int) {
				_, _ = st.Do(context.Background(), "traffic.reading", [2]int{done, total})
			})
			_, _ = st.Do(context.Background(), "traffic.fetched", trafficRead{gen, since, frames, err})
		}()
		return map[string]any{"url": url, "hours": hours, "reading": true}, nil
	})

	st.HandleInternal("traffic.reading", func(w *state.World, p any) (any, error) {
		n, ok := p.([2]int)
		if !ok {
			return nil, WrongCallback("traffic.reading")
		}
		for i := range w.Jobs {
			if w.Jobs[i].ID == "traffic" && !w.Jobs[i].Finished {
				w.Jobs[i].Done, w.Jobs[i].Total = n[0], n[1]
			}
		}
		return nil, nil
	})

	st.HandleInternal("traffic.fetched", func(w *state.World, p any) (any, error) {
		got, ok := p.(trafficRead)
		if !ok {
			return nil, WrongCallback("traffic.fetched")
		}
		if got.gen != s.traffic.gen || !s.traffic.reading {
			return nil, nil
		}
		s.traffic.reading = false
		if got.err != nil {
			s.traffic.failed = plain.Why(got.err)
			endReplayJob(w, "traffic", "reading the traffic failed: "+s.traffic.failed)
			return nil, nil //nolint:nilerr // reported above; the callback did its job
		}
		s.loadTraffic(got)
		endReplayJob(w, "traffic", "")
		w.Say(fmt.Sprintf("%d packets to carry, over %g hours of the run", len(s.traffic.frames), s.traffic.hours))
		return nil, nil
	})

	st.Handle("traffic.status", func(_ *state.World, _ any) (any, error) {
		return s.trafficStatus(), nil
	})
	st.Handle("traffic.stop", func(w *state.World, _ any) (any, error) {
		if s.traffic.reading {
			w.Jobs = finishJob(w.Jobs, "traffic")
		}
		s.traffic = networkTraffic{gen: s.traffic.gen + 1}
		return s.trafficStatus(), nil
	})
}

// trafficKeys is each imported node's name by its real public key.
func trafficKeys(nodes []scenario.Node) map[string]string {
	out := map[string]string{}
	for _, n := range nodes {
		if n.PublicKey != "" {
			out[strings.ToLower(n.PublicKey)] = n.Name
		}
	}
	return out
}

// loadTraffic starts the stretch at this moment of the run.
func (s *Sim) loadTraffic(got trafficRead) {
	var now uint32
	if s.eng != nil {
		now = s.eng.NowMs()
	}
	names, used := trafficKeys(s.nodes), map[string]bool{}
	for _, f := range got.frames {
		name, ok := names[f.By]
		if !ok {
			continue
		}
		used[name] = true
		s.traffic.frames = append(s.traffic.frames, trafficFrame{
			atMs: now + uint32(f.At.Sub(got.since).Milliseconds()), node: name, bytes: f.Raw, sent: f.Sent})
	}
	s.traffic.nodes, s.traffic.lastMs = len(used), now
}

// fireTraffic carries every packet whose moment has come. A run started again
// starts the traffic again.
func (s *Sim) fireTraffic() {
	t := &s.traffic
	if len(t.frames) == 0 || s.eng == nil {
		return
	}
	now := s.eng.NowMs()
	if now < t.lastMs {
		t.next = sort.Search(len(t.frames), func(i int) bool { return t.frames[i].atMs >= now })
	}
	t.lastMs = now
	for ; t.next < len(t.frames) && t.frames[t.next].atMs <= now; t.next++ {
		f := t.frames[t.next]
		at, ok := s.nodeIndex(f.node)
		if !ok {
			continue
		}
		if !f.sent {
			if taken, err := s.eng.DeliverFrame(at, f.bytes, 0); taken && err == nil {
				continue
			}
		}
		s.eng.InjectFrame(at, f.bytes)
	}
}

func (s *Sim) trafficStatus() map[string]any {
	t := &s.traffic
	out := map[string]any{"url": t.url, "hours": t.hours, "total": len(t.frames), "sent": t.next,
		"nodes": t.nodes, "reading": t.reading, "failed": t.failed, "per_hour": 0.0}
	if t.hours > 0 {
		out["per_hour"] = float64(len(t.frames)) / t.hours
	}
	return out
}
