package power

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// minSpanMs is how much run a measured draw needs before a year is built on
// it: the first seconds are a boot, and a year at a boot's current is a
// different board.
const minSpanMs = 60_000

// yearAt is power.year's answer for one node: at the duty cycle asked for,
// or at the draw this run measured.
func yearAt(s *session.Sim, w *state.World, n scenario.Node, wr *wiring, p any) (any, error) {
	sp := s.Supply(n.Name)
	out := map[string]any{"node": n.Name, "weather_year": sp.WeatherYear}
	var e *state.Energy
	var err error
	if duty, ok := session.NamedNum(p, "duty_pct"); ok {
		e, err = session.EnergyFor(n, duty, sp)
		out["duty_pct"], out["measured_by"] = duty, "duty"
	} else {
		l, _, by := measure(s, w, n, sp, wr)
		if l.SpanMs < minSpanMs || l.AvgMA <= 0 {
			return nil, fmt.Errorf("%s has not run long enough to measure what it draws: play at least a minute first", n.Name)
		}
		e, err = session.EnergyAtDraw(n, l.AvgMA, sp)
		out["draw_ma"], out["measured_by"] = l.AvgMA, by
	}
	if err != nil {
		return nil, err
	}
	out["soc"], out["worst_soc"], out["worst_day"], out["dead_days"] = e.SoC, e.WorstSoC, e.WorstDay, e.DeadDays
	out["autonomy_days"] = e.AutonomyDays
	return out, nil
}
