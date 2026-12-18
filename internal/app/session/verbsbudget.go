// What a link costs and what a node spends: the link budget for a selection,
// and the solar and battery study for one node or the selection.
package session

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
)

func registerBudgetVerbs(st *state.Store, s *Sim) {
	st.Handle("budget.for_selection", func(w *state.World, _ any) (any, error) {
		at := -1
		for i := range w.Nodes {
			if w.Nodes[i].Selected {
				at = i
				break
			}
		}
		w.Budgets = s.budgetsFor(at, w.Links)
		// The cut-through follows the budget: same pair, same numbers, so the
		// Link panel's picture and its margins cannot disagree.
		if len(w.Budgets) == 2 {
			s.profileFor(st, w.Budgets[0].From, w.Budgets[0].To,
				w.Budgets[0].MarginDB, w.Budgets[1].MarginDB)
		} else {
			w.LinkProfile = nil
		}
		return map[string]any{"budgets": len(w.Budgets)}, nil
	})

	st.Handle("energy.enable", func(w *state.World, p any) (any, error) {
		on, ok := BoolField(p, "on")
		if ok {
			energyOn.Store(on)
		}
		return map[string]any{"on": EnergyEnabled()}, nil
	})

	st.Handle("node.energy", func(w *state.World, p any) (any, error) {
		if !EnergyEnabled() {
			return nil, ErrEnergyDisabled
		}
		name := primaryString(p, "node")
		at := -1
		for i := range w.Nodes {
			w.Nodes[i].Selected = w.Nodes[i].Name == name
			if w.Nodes[i].Selected {
				at = i
			}
		}
		if at < 0 {
			return nil, noSuchNode(name)
		}
		duty := 0.0
		for _, v := range w.Scores {
			if v.Name == name {
				duty = v.DutyCyclePct
			}
		}
		e, err := EnergyFor(s.nodes[at], duty, s.Supply(s.nodes[at].Name))
		if err != nil {
			return nil, err
		}
		w.Energy = e
		w.Say(fmt.Sprintf("%s: worst state of charge %.0f%% on day %d, %d dead days",
			e.Node, e.WorstSoC*100, e.WorstDay, e.DeadDays))
		return energyAnswer(e), nil
	})

	st.Handle("energy.for_selection", func(w *state.World, _ any) (any, error) {
		if !EnergyEnabled() {
			return nil, ErrEnergyDisabled
		}
		at := -1
		for i := range w.Nodes {
			if w.Nodes[i].Selected {
				at = i
				break
			}
		}
		if at < 0 || at >= len(s.nodes) {
			return nil, fmt.Errorf("no node selected")
		}
		// The duty cycle the run measured, not one typed into a form.
		duty := 0.0
		for _, v := range w.Scores {
			if v.Name == w.Nodes[at].Name {
				duty = v.DutyCyclePct
			}
		}
		e, err := EnergyFor(s.nodes[at], duty, s.Supply(s.nodes[at].Name))
		if err != nil {
			return nil, err
		}
		w.Energy = e
		w.Say(fmt.Sprintf("%s: worst state of charge %.0f%% on day %d, %d dead days",
			e.Node, e.WorstSoC*100, e.WorstDay, e.DeadDays))
		return energyAnswer(e), nil
	})
}

// energyAnswer is the year as a caller reads it. Kept only in the snapshot,
// a window had nothing to show for the button that ran it, and a script had
// to go to the status line for the figures.
func energyAnswer(e *state.Energy) map[string]any {
	return map[string]any{"node": e.Node, "duty_pct": e.DutyPct, "worst_soc": e.WorstSoC,
		"worst_day": e.WorstDay, "dead_days": e.DeadDays, "autonomy_days": e.AutonomyDays,
		"daily_min_soc": e.SoC}
}
