package session

import (
	"math"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// Who has been busiest lately. The engine keeps running totals, so a stretch
// shorter than the run is the difference between the totals now and the totals
// as they stood when it began, which means keeping some of the latter.

const (
	// scoreKeepMs is the longest stretch that can be asked for short of the
	// whole run, and scoreEveryMs how far apart the kept totals are.
	scoreKeepMs  = 600_000
	scoreEveryMs = 5_000
	// dutyNear is the share of the duty limit from which a node is close to it.
	dutyNear = 0.8
)

type scoreMark struct {
	atMs   uint32
	scores []state.Score
}

// scoreMarks is touched only on the store's goroutine.
type scoreMarks []scoreMark

// record keeps the totals as they stand, and starts again when the clock has
// gone back.
func (m *scoreMarks) record(nowMs uint32, scores []state.Score) {
	h := *m
	if n := len(h); n > 0 {
		if nowMs < h[n-1].atMs {
			h = nil
		} else if nowMs-h[n-1].atMs < scoreEveryMs {
			return
		}
	}
	h = append(h, scoreMark{nowMs, scores})
	// One mark older than the longest stretch stays, for the stretch to start at.
	for len(h) > 1 && nowMs-h[1].atMs >= scoreKeepMs {
		h = h[1:]
	}
	*m = h
}

// since is what each node did in the last lastMs, busiest first, and how long
// that was: from the nearest kept total at or before it, or the whole run where
// the run is shorter or lastMs is nothing.
func (m *scoreMarks) since(nowMs, lastMs uint32, scores []state.Score) ([]state.Score, uint32) {
	marks := *m
	out := append([]state.Score(nil), scores...)
	span := nowMs
	if lastMs > 0 && lastMs < nowMs {
		i := sort.Search(len(marks), func(i int) bool { return marks[i].atMs > nowMs-lastMs }) - 1
		if i >= 0 && marks[i].atMs > 0 {
			span = nowMs - marks[i].atMs
			subtract(out, marks[i].scores, span)
		}
	}
	for i := range out {
		if math.IsNaN(out[i].DutyCyclePct) || math.IsInf(out[i].DutyCyclePct, 0) {
			out[i].DutyCyclePct = 0
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].DutyCyclePct != out[b].DutyCyclePct {
			return out[a].DutyCyclePct > out[b].DutyCyclePct
		}
		return out[a].Sent > out[b].Sent
	})
	return out, span
}

func subtract(now, then []state.Score, spanMs uint32) {
	was := make(map[string]state.Score, len(then))
	for _, s := range then {
		was[s.Name] = s
	}
	for i := range now {
		n, w := &now[i], was[now[i].Name]
		n.Sent -= w.Sent
		n.Heard -= w.Heard
		n.AirtimeMs -= w.AirtimeMs
		n.UniqueDelivery -= w.UniqueDelivery
		n.RedundantRelay -= w.RedundantRelay
		n.DutyCyclePct = n.AirtimeMs / float64(spanMs) * 100
	}
}

func registerScores(st *state.Store, s *Sim) {
	st.Handle("nodes.scores", func(w *state.World, p any) (any, error) {
		last, given := numField(p, "last_s")
		if given && (last < 0 || last > scoreKeepMs/1000) {
			return nil, badParams("last_s runs from 0, the whole run, to %d", scoreKeepMs/1000)
		}
		rows, span := s.marks.since(w.NowMs, uint32(last*1000), w.Scores)
		out := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			if r.Sent == 0 && r.Heard == 0 {
				continue
			}
			row := map[string]any{"name": r.Name, "sent": r.Sent, "heard": r.Heard,
				"airtime_ms": r.AirtimeMs, "duty_cycle_pct": r.DutyCyclePct,
				"unique_deliveries": r.UniqueDelivery, "redundant_relays": r.RedundantRelay}
			switch {
			case r.DutyCyclePct >= engine.DutyLimitPct:
				row["duty"] = "over"
			case r.DutyCyclePct >= engine.DutyLimitPct*dutyNear:
				row["duty"] = "near"
			}
			out = append(out, row)
		}
		return map[string]any{"scores": out, "over_ms": span, "duty_limit_pct": engine.DutyLimitPct}, nil
	})
}
