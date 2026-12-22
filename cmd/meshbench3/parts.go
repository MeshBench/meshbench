package main

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"math"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/session/boundary"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Part is one slice of the session's snapshot, asked for by the panel that
// draws it. The view goes out eight times a second and stays small; a table
// of every build or every board is fetched only while it is on screen.
func (b *Bridge) Part(name string) any {
	if name == "runs" {
		// Saved runs are files on this machine, there with nothing open.
		return session.LoadRuns()
	}
	s := b.snap()
	if s == nil && b.spare != nil {
		// The library and the boards are this machine's, so with nothing
		// open on the Field they are read through the board's session.
		if l := b.spare(); l != nil {
			s = l.st.Snapshot()
		}
	}
	if s == nil {
		return nil
	}
	switch name {
	case "scores":
		return scores(s.Scores)
	case "boards":
		return map[string]any{"rows": s.BoardMatrix, "version": s.BoardMatrixVersion}
	case "endpoints":
		return map[string]any{"apps": s.Endpoints, "sdr": s.SDRSources}
	case "routes":
		rs := s.RouteSearch
		return map[string]any{"routes": s.Routes, "from": rs.From, "to": rs.To, "busy": rs.Busy, "failed": rs.Failed, "gap": rs.Gap}
	case "plan":
		return map[string]any{"sends": s.Sends, "asserts": s.Assertions}
	case "matrix":
		return matrix(s.Matrix)
	case "areas":
		return map[string]any{"areas": areaNames(s.Areas), "marginKm": s.MarginKm, "outside": outside(s)}
	case "experiment":
		// The arms are in the view already, made safe for JSON there.
		// What an arm can be crossed on is the session's list, with the values
		// worth trying first, so the window offers exactly what vary accepts.
		return map[string]any{"runs": s.ExperimentRuns, "verdict": s.ExperimentVerdict, "vary": session.VaryParams}
	case "waterfall":
		return waterfall(s)
	case "study":
		return map[string]any{"import": s.Import, "excessDb": s.ExcessLossDB, "calibrated": s.Calibrated,
			"observed": len(s.Observed), "heard": heard(s.Observed), "residuals": s.Residuals, "jobs": jobs(s.Jobs), "feed": s.Feed}
	case "fleet":
		return map[string]any{"command": s.FleetCommand, "replies": s.FleetReplies}
	case "jobs":
		return jobs(s.Jobs)
	}
	return nil
}

// jobs is the long operations in flight, without the cancel each carries,
// which is a function and cannot cross to the window.
func jobs(js []state.Job) []map[string]any {
	out := make([]map[string]any, 0, len(js))
	for _, j := range js {
		out = append(out, map[string]any{"id": j.ID, "what": j.What, "done": j.Done, "total": j.Total,
			"finished": j.Finished, "failed": j.Failed, "cancellable": j.Cancel != nil})
	}
	return out
}

// outside counts the nodes a prune would remove, by the same test the
// prune uses, so the number said before is the number that goes.
func outside(s *state.Snapshot) int {
	if len(s.Areas) == 0 {
		return 0
	}
	areas := make([]scenario.Boundary, 0, len(s.Areas))
	for _, a := range s.Areas {
		areas = append(areas, scenario.Boundary{Name: a.Name, Rings: rings(a.Rings), Holes: rings(a.Holes)})
	}
	n := 0
	for _, x := range s.Nodes {
		if !boundary.WithinAny(areas, x.Lat, x.Lon, s.MarginKm) {
			n++
		}
	}
	return n
}

func rings(rs [][]state.Point) []scenario.Ring {
	out := make([]scenario.Ring, 0, len(rs))
	for _, r := range rs {
		ring := make(scenario.Ring, 0, len(r))
		for _, p := range r {
			ring = append(ring, scenario.LatLon{Lat: p.Lat, Lon: p.Lon})
		}
		out = append(out, ring)
	}
	return out
}

// scores zeroes a duty cycle worked out over no time at all, which comes
// out as NaN at the very start of a run and would fail the whole table.
func scores(in []state.Score) []state.Score {
	out := make([]state.Score, len(in))
	for i, x := range in {
		if math.IsNaN(x.DutyCyclePct) || math.IsInf(x.DutyCyclePct, 0) {
			x.DutyCyclePct = 0
		}
		if math.IsNaN(x.AirtimeMs) {
			x.AirtimeMs = 0
		}
		out[i] = x
	}
	return out
}

// matrix sends a not-run cell as null: JSON has no NaN, and a cell that did
// not run must not arrive looking like one that measured zero.
func matrix(m *state.Matrix) map[string]any {
	if m == nil {
		return nil
	}
	vs := make([]any, len(m.Values))
	for i, v := range m.Values {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			vs[i] = v
		}
	}
	return map[string]any{"metric": m.Metric, "arms": m.Arms, "seeds": m.Seeds, "values": vs}
}

func areaNames(as []state.Area) []string {
	out := make([]string, 0, len(as))
	for _, a := range as {
		out = append(out, a.Name)
	}
	return out
}

// waterfall is the last spectrogram as an image the page can show. Its box
// is time against frequency rather than a place, so the bounds are left out.
func waterfall(s *state.Snapshot) map[string]any {
	w := s.Waterfall
	if w == nil || w.Image == nil {
		return map[string]any{"note": s.WaterfallNote}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, w.Image); err != nil {
		return map[string]any{"note": err.Error()}
	}
	return map[string]any{"node": w.Node, "note": s.WaterfallNote,
		"url": "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())}
}

// heard is the newest receptions the real network reported, a row each, for
// the window's table of them. Two hundred is more than a person reads; the
// count beside it says how many there are in all. An SNR the feed did not
// give is absent, never a zero.
func heard(obs []state.Observed) []map[string]any {
	from := max(0, len(obs)-200)
	out := make([]map[string]any, 0, len(obs)-from)
	for _, o := range obs[from:] {
		r := map[string]any{"at": o.At.UnixMilli(), "by": o.Receiver, "from": o.Origin, "via": o.Transmitter, "hops": o.HopCount, "packet": o.PacketID}
		if o.HasSNR {
			r["snr"] = o.SNRdB
		}
		out = append(out, r)
	}
	return out
}
