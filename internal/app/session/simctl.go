// Driving a run from outside the window.
//
// These five verbs are what a script needs and a person does not: a person
// presses play and watches, a script has to start a run of a stated length,
// ask whether it has finished, and get the same run again tomorrow. They
// existed on the old control socket and had no equivalent here, so anything
// automated against MeshBench - CI, a sweep driver, the study harness - could
// not be pointed at this build at all.
package session

import (
	"fmt"
	"math"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// registerSimControl adds the run-from-a-script verbs.
func registerSimControl(st *state.Store, s *Sim) {
	// sim.run: play until a stated simulated time, then stop on its own.
	//
	// Asynchronous by construction - it sets a limit and returns, rather than
	// stepping the engine here. Stepping inside a handler would block the
	// store's goroutine, so nothing would draw and no other verb would be
	// answered for the length of the run, which is indistinguishable from a
	// hang.
	st.Handle("sim.run", func(w *state.World, p any) (any, error) {
		// To the end of a 32-bit millisecond clock, which is 49 days: past it
		// the end of the run wrapped round to before its beginning.
		v, err := numInRange("sim.run", "for_ms", p, 10_000, 1, float64(math.MaxUint32-w.NowMs))
		if err != nil {
			return nil, err
		}
		w.RunUntilMs = w.NowMs + uint32(v)
		w.Playing = true
		w.Say(fmt.Sprintf("running to %.1f s", float64(w.RunUntilMs)/1000))
		return map[string]any{
			"running": true, "until_ms": w.RunUntilMs, "now_ms": w.NowMs,
		}, nil
	})

	// sim.state: the one a caller polls, so it must be cheap and must never
	// fail before a network is loaded.
	st.Handle("sim.state", func(w *state.World, _ any) (any, error) {
		// warming and links_measured are the two halves of "did the measurement
		// happen": running, and finished. A script that reads "not warming" as
		// "measured" believes a matrix nobody walked. The stored ground says
		// what any of it stood on, and comes off the world rather than off the
		// disk so this stays the cheap verb it has to be.
		measured := s.linksMeasured()
		// And whether this run's instants may be quoted against another run's
		// at all. The seed is answered a line above, and a seed is read as a
		// promise: a script that has one assumes it can run the scenario again
		// and diff the two. That promise does not survive an emulated node, and
		// the place to say so is the verb everything polls rather than a
		// document nobody reaches from inside a script.
		why := s.notReproducible()
		return map[string]any{
			"playing":              w.Playing,
			"now_ms":               w.NowMs,
			"until_ms":             w.RunUntilMs,
			"events":               w.EventTotal,
			"step_ms":              st.StepMs(),
			"seed":                 w.Seed,
			"warming":              s.warming(),
			"links_measured":       measured,
			"ground":               w.Ground.Map(),
			"reproducible":         why == "",
			"not_reproducible_why": why,
		}, nil
	})

	// sim.seed: repeats of one seed are identical by design, so a study that
	// wants to know whether a difference is real rather than one draw has to
	// vary this. Setting it rebuilds, because a seed applied halfway through
	// a run is neither of the two runs it claims to be.
	//
	// By design, and not on a scenario carrying an emulated node: that one's
	// timing comes from a clock the seed does not reach. sim.state says which
	// of the two this is.
	st.Handle("sim.seed", func(w *state.World, p any) (any, error) {
		if v, ok := numField(p, "seed"); ok && v > 0 {
			w.Seed = uint64(v)
			if err := s.rebuild(w); err != nil {
				return nil, err
			}
			w.Links = nil
			s.warm(st, len(s.nodes))
		}
		return map[string]any{"seed": w.Seed}, nil
	})

	// sim.settle advances the engine without the run being on. Provisioning
	// queues commands at each node's serial input, and time has to move for
	// the firmware to read and act on them - the old workbench steps sixty
	// after configuring, and without the same here a paused mesh has been
	// told everything and heard nothing.
	st.Handle("sim.settle", func(w *state.World, p any) (any, error) {
		if s.eng == nil {
			return nil, ErrNoSimulation
		}
		n := 60
		if v, ok := numField(p, "steps"); ok && v > 0 {
			n = int(v)
		}
		for i := 0; i < n; i++ {
			s.step(w)
		}
		w.NowMs = s.eng.NowMs()
		return map[string]any{"now_ms": w.NowMs, "steps": n}, nil
	})

	st.Handle("sim.reset", func(w *state.World, _ any) (any, error) {
		w.Playing, w.RunUntilMs = false, 0
		if err := s.rebuild(w); err != nil {
			return nil, err
		}
		// The clock went back to zero, so what the schedule has already said
		// has to go with it - or a repeating send would sit waiting out an
		// interval measured against a run that no longer exists.
		s.resetSendClock()
		// A reset is a stopped run, waiting for play.
		s.comeBack = false
		w.Links = nil
		s.warm(st, len(s.nodes))
		w.Say("reset")
		return map[string]any{"seed": w.Seed, "now_ms": w.NowMs}, nil
	})

	// study.margin: how far outside the boundary a node still matters. It was
	// readable everywhere and settable nowhere but the fixture file.
	st.Handle("study.margin", func(w *state.World, p any) (any, error) {
		if v, ok := numField(p, "km"); ok && v >= 0 {
			w.MarginKm = v
			w.Say(fmt.Sprintf("study margin %g km", v))
		}
		return map[string]any{"km": w.MarginKm}, nil
	})

	// sim.speed: the old socket said "factor" and meant a multiplier of real
	// time; this build paces in simulated milliseconds per tick, which is the
	// same control said honestly. A factor is accepted and converted so an
	// existing script keeps working.
	st.Handle("sim.speed", func(w *state.World, p any) (any, error) {
		step, stepSaid, err := namedNumAsked("sim.speed", "step_ms", p)
		if err != nil {
			return nil, err
		}
		factor, factorSaid, err := namedNumAsked("sim.speed", "factor", p)
		if err != nil {
			return nil, err
		}
		if stepSaid || factorSaid {
			if !stepSaid {
				step = float64(baseStepMs) * factor
			}
			// Said in the caller's own unit: a factor refused as a step is a
			// number they never typed.
			if math.IsNaN(step) || step < 1 || step > state.MaxStepMs {
				return nil, badParams("sim.speed takes a factor from %g to %g, or step_ms from 1 to %d",
					1.0/baseStepMs, float64(state.MaxStepMs)/baseStepMs, state.MaxStepMs)
			}
			st.SetStepMs(uint32(step))
		}
		w.Say(speedLine(st.StepMs()))
		return map[string]any{"step_ms": st.StepMs()}, nil
	})
}

// speedLine says how fast a run is asked to go, as the speed control offers it.
func speedLine(step uint32) string {
	if step >= state.MaxStepMs {
		return "speed: as fast as it can"
	}
	return fmt.Sprintf("speed: %gx", float64(step)/baseStepMs)
}

// baseStepMs is what a factor of one means.
const baseStepMs = 10

// SpeedFactor is a tick size as the speed asked for: how many simulated
// seconds pass in one, if the machine can keep up.
func SpeedFactor(stepMs uint32) float64 { return float64(stepMs) / baseStepMs }
