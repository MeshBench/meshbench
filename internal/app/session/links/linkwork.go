package links

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/propagation"
	"github.com/MeshBench/meshbench/internal/rf/terrain"
	"github.com/MeshBench/meshbench/internal/study/linkbudget"
	"github.com/MeshBench/meshbench/internal/study/pathview"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// pairAsk is everything a worker needs to answer for a pair, gathered on the
// store's goroutine so that the worker reads no Sim state of its own.
type pairAsk struct {
	a, b             pairEnd
	freq, excess     float64
	assumedFreq      string
	terr             propagation.Terrain
	built            func(a, b [3]float64) float64
	priced           bool
	pin              scenario.PinnedLink
	pinned, pinnable bool
}

func askPair(s *session.Sim, a, b pairEnd) pairAsk {
	freq := s.FreqMHz()
	assumedFreq := ""
	if freq <= 0 {
		// Two places can be asked about before any scenario is loaded; the
		// band is assumed and said, rather than refused.
		freq = 868
		assumedFreq = ", 868 MHz assumed"
	}
	terr := s.Terrain()
	excess := s.ExcessLossDB()
	built, priced := s.BuildingLoss(terr, freq), s.Environment() != nil
	pin, pinned := session.PinnedLoss(s.PinnedLinks(), a.n.Name, b.n.Name)
	_, errA := nodeEnd(s, a.n.Name)
	_, errB := nodeEnd(s, b.n.Name)
	pinnable := errA == nil && errB == nil
	return pairAsk{a: a, b: b, freq: freq, excess: excess, assumedFreq: assumedFreq,
		terr: terr, built: built, priced: priced, pin: pin, pinned: pinned, pinnable: pinnable}
}

// work computes the cut-through and both margins.
func (q pairAsk) work() (*pairResult, error) {
	cut, err := pathview.Analyse(q.terr,
		q.a.n.Position.Lat, q.a.n.Position.Lon, q.a.n.HeightAGLm,
		q.b.n.Position.Lat, q.b.n.Position.Lon, q.b.n.HeightAGLm, q.freq, 256)
	if err != nil {
		return nil, err
	}
	pts := make([]terrain.Point, 0, len(cut.Samples))
	for _, sm := range cut.Samples {
		pts = append(pts, terrain.Point{DistM: sm.DistM, HeightM: sm.GroundM})
	}
	// The margins come from exactly the model the chart draws - free
	// space plus the Bullington edges plus the calibrated excess, and the
	// buildings where some are loaded - so
	// the picture and the numbers cannot tell different stories.
	loss := terrain.FSPLdB(cut.DistanceKm, q.freq) +
		terrain.MultiEdgeLossDB(pts, q.a.n.HeightAGLm, q.b.n.HeightAGLm, q.freq) +
		q.excess + q.built(
		[3]float64{q.a.n.Position.Lat, q.a.n.Position.Lon, q.a.n.HeightAGLm},
		[3]float64{q.b.n.Position.Lat, q.b.n.Position.Lon, q.b.n.HeightAGLm})
	model := loss
	if q.pinned {
		// The engine runs this pair on the measurement, so the margins
		// the panel shows are the ones the simulation will use.
		loss = q.pin.LossDB
	}
	ab := linkbudget.OneWayDB(q.a.n, q.b.n, loss)
	ba := linkbudget.OneWayDB(q.b.n, q.a.n, loss)
	p := session.StateProfile(cut, q.a.label, q.b.label, ab, ba,
		q.a.n.HeightAGLm, q.b.n.HeightAGLm, q.freq)
	ground := "no buildings"
	if q.priced {
		ground = "terrain and buildings"
	}
	p.Assumed = fmt.Sprintf(
		"%s + %.1f dB excess, default noise floor%s", ground, q.excess, q.assumedFreq)
	p.Pinnable = q.pinnable
	if q.pinned {
		p.Pinned, p.PinnedDB, p.ModelDB, p.PinnedNote = true, q.pin.LossDB, model, q.pin.Note
		p.Assumed = fmt.Sprintf("a measured path loss, default noise floor%s", q.assumedFreq)
	}
	return &pairResult{
		profile: p,
		budgets: []state.Budget{
			{From: q.a.label, To: q.b.label, MarginDB: ab,
				Terms: session.TermsOf(linkbudget.Terms(q.a.n, q.b.n, loss))},
			{From: q.b.label, To: q.a.label, MarginDB: ba,
				Terms: session.TermsOf(linkbudget.Terms(q.b.n, q.a.n, loss))},
		},
	}, nil
}
