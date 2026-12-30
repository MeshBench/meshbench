package session

import "github.com/MeshBench/meshbench/internal/app/state"

// startReadouts puts everything read off a run back to nothing: the clock and
// what it was that happened. The readouts are otherwise only refreshed by a
// tick, and a stopped run does not tick, so whatever the last engine left
// stayed on screen until somebody pressed play.
func (s *Sim) startReadouts(w *state.World) {
	w.NowMs = 0
	w.Events, w.EventTotal, w.Counts = nil, 0, state.EventCounts{}
	w.Trails, w.Packet = nil, nil
	w.Scores, w.Series = nil, state.NodeSeries{}
	s.marks, s.history = nil, nil
}

// leaveResults forgets what was worked out about the network just replaced. A
// new one opened with the last one's traffic in its timeline, its clock
// part-way through, and coverage on its map from a site it does not have.
func (s *Sim) leaveResults(w *state.World) {
	s.network++
	s.startReadouts(w)
	w.Coverage, w.Waterfall, w.WaterfallNote = nil, nil, ""
	w.Budgets, w.LinkProfile = nil, nil
	w.Routes, w.RouteSearch = nil, state.RouteSearch{}
	s.traffic = networkTraffic{gen: s.traffic.gen + 1}
	w.Residuals, w.Energy, w.Results = nil, nil, nil
	s.listened = nil
}
