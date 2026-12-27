// Which physics decides reception.
//
// One verb, one field, one honest rule: the mode is stamped into the world so
// every snapshot, every saved run and every export says which model produced
// it. The two modes share the whole scenario - terrain, budgets, antennas,
// timing, seed - so the same run can be replayed under either and the diff is
// a measurement of where the fast model lies, not an argument.
package session

import (
	"context"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/environ"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// rfModeOf normalises the stored string; empty is calculated, the default
// every existing scenario keeps.
func rfModeOf(s string) engine.RFMode {
	if s == "waveform" {
		return engine.RFWaveform
	}
	return engine.RFCalculated
}

func registerRFMode(st *state.Store, s *Sim) {
	// Applies live to a built engine - the switch lands on a whole-transmission
	// boundary - and to every engine built after.
	st.Handle("rf.mode", func(w *state.World, p any) (any, error) {
		// Asked with nothing, this reports rather than refuses. A script that
		// has to know which physics produced a number had no way to ask: the
		// only reader was the snapshot, which a socket client does not have,
		// so the choice was to set a mode it did not want in order to find out
		// what the mode had been.
		mode, asked, err := rfModeAsked(p)
		if err != nil {
			return nil, err
		}
		if !asked {
			return map[string]any{"mode": string(rfModeOf(s.rfMode))}, nil
		}
		return setRFMode(w, s, mode)
	})

	// Shared logic called directly, never st.Do from inside a handler -
	// this goroutine IS the store, and asking it to do something is a wait
	// for yourself.
	st.Handle("rf.toggle", func(w *state.World, _ any) (any, error) {
		next := "waveform"
		if s.rfMode == "waveform" {
			next = "calculated"
		}
		return setRFMode(w, s, next)
	})
}

// rfModeAsked separates "no mode was named" from "a mode was named and cannot
// be read".
//
// The distinction is the whole of the getter: absent has an answer - report
// what is in force - and a mode of the wrong type has none, so it is refused
// rather than falling through to that report. A caller who sent a number and
// was told the current mode would read it as the mode they had just set.
func rfModeAsked(p any) (string, bool, error) {
	switch v := p.(type) {
	case nil:
		return "", false, nil
	case string:
		return v, true, nil
	case map[string]any:
		raw, present := v["mode"]
		if !present || raw == nil {
			return "", false, nil
		}
		s, ok := raw.(string)
		if !ok {
			return "", false, badParams(
				"rf.mode: mode is a %T; it takes \"calculated\" or \"waveform\"", raw)
		}
		return s, true, nil
	}
	return "", false, badParams("rf.mode takes \"calculated\" or \"waveform\", "+
		"or nothing at all to report the mode in force; it was given %T", p)
}

// setRFMode is the one place the physics flips: validation, the engine, the
// prefs, and the announcement.
func setRFMode(w *state.World, s *Sim, mode string) (any, error) {
	switch mode {
	case "calculated", "waveform":
	default:
		return nil, fmt.Errorf("rf.mode is calculated or waveform, not %q", mode)
	}
	s.rfMode = mode
	if s.eng != nil {
		s.eng.SetRFMode(rfModeOf(mode))
	}
	w.RFMode = mode
	s.prefs.RFMode = mode
	_ = s.savePrefs(w)
	if mode == "waveform" {
		w.Say("waveform RF: reception is decided by the full receive " +
			"chain - demodulation, FEC and CRC")
	} else {
		w.Say("calculated RF: reception is decided by link budgets and " +
			"demodulator floors - the fast model")
	}
	return map[string]any{"mode": mode}, nil
}

// engineRealism translates the panel's switch set to the engine's.
func engineRealism(r state.RFRealism) engine.Realism {
	return engine.Realism{
		OscillatorPPM: r.OscPPM, MultipathEchoDB: r.MultipathDB,
		FadingHz: r.FadingHz, ImplementationLossDB: r.ImplLossDB,
		SaturationDBm: r.SaturationDBm,
	}
}

func registerRFRealism(st *state.Store, s *Sim) {
	st.Handle("rf.realism", func(w *state.World, p any) (any, error) {
		r := s.realism
		if v, ok := namedNum(p, "osc_ppm"); ok {
			r.OscPPM = v
		}
		if v, ok := namedNum(p, "multipath_db"); ok {
			r.MultipathDB = v
		}
		if v, ok := namedNum(p, "fading_hz"); ok {
			r.FadingHz = v
		}
		if v, ok := namedNum(p, "impl_loss_db"); ok {
			r.ImplLossDB = v
		}
		if v, ok := namedNum(p, "saturation_dbm"); ok {
			r.SaturationDBm = v
		}
		s.realism = r
		if s.eng != nil {
			s.eng.SetRealism(engineRealism(r))
		}
		w.RFRealism = r
		s.prefs.OscPPM, s.prefs.MultipathDB, s.prefs.FadingHz = r.OscPPM, r.MultipathDB, r.FadingHz
		s.prefs.ImplLossDB, s.prefs.SaturationDBm = r.ImplLossDB, r.SaturationDBm
		_ = s.savePrefs(w)
		w.Say("RF realism updated - the switches are stamped into every result")
		return map[string]any{"realism": r}, nil
	})

	st.Handle("node.truerf", func(w *state.World, p any) (any, error) {
		name, _ := stringField(p, "node")
		on, _ := boolField(p, "on")
		found := false
		for i := range s.nodes {
			if s.nodes[i].Name == name {
				s.nodes[i].TrueRF = on
				found = true
			}
		}
		if !found {
			return nil, noSuchNode(name)
		}
		if s.eng != nil {
			s.eng.SetTrueRF(name, on)
		}
		for i := range w.Nodes {
			if w.Nodes[i].Name == name {
				w.Nodes[i].TrueRF = on
			}
		}
		if on {
			w.Say(name + " now takes waveform verdicts, whatever the run mode")
		} else {
			w.Say(name + " is back on the run's own RF mode")
		}
		return map[string]any{"node": name, "true_rf": on}, nil
	})
}

// registerRFEnvironment wires the buildings switch: point the session at an
// environment tile directory (built by tools/envgen) and both RF modes start
// pricing buildings into the path budget. Off is bare earth, exactly as
// before.
func registerRFEnvironment(st *state.Store, s *Sim) {
	st.Handle("rf.environment", func(w *state.World, p any) (any, error) {
		// The same setter-with-no-getter this file's other verb had. Whether
		// buildings were priced into a path is part of what produced a number,
		// so a script reporting a result has to be able to ask - and the only
		// way to find out was to set one, which changes the answer.
		if askedNothing(p) {
			return map[string]any{"environment": s.envDir}, nil
		}
		dir, _ := stringField(p, "dir")
		if on, ok := boolField(p, "on"); ok && !on {
			s.envDir = ""
			s.envView = nil
			w.RFEnvironment = ""
			s.prefs.EnvironmentDir = ""
			_ = s.savePrefs(w)
			w.Say("buildings are not counted")
			s.priceAgain(st, w, nil)
			return map[string]any{"environment": ""}, nil
		}
		if dir == "" {
			return nil, fmt.Errorf("rf.environment needs a dir (tiles from tools/envgen) or on:false")
		}
		s.envDir = dir
		s.envView = nil
		w.RFEnvironment = dir
		s.prefs.EnvironmentDir = dir
		_ = s.savePrefs(w)
		w.Say("buildings are counted in every path")
		s.priceAgain(st, w, environ.OpenTiles(dir))
		return map[string]any{"environment": dir}, nil
	})
}

// priceAgain measures every link, and draws the coverage on the map, with the
// buildings now in force. The matrix was only emptied, so the links on the map
// stayed as they were priced before until something else measured them.
func (s *Sim) priceAgain(st *state.Store, w *state.World, env environ.Provider) {
	if s.eng == nil {
		return
	}
	s.eng.Env = env
	// Keeping any cached loss would mix two physics in one matrix.
	s.eng.DropLinkCache()
	s.reFingerprint()
	s.warm(st, len(s.nodes))
	if w.Coverage != nil {
		go func() { _, _ = st.Do(context.Background(), "coverage.redraw", nil) }()
	}
}

// RFModeName is which physics this session decides reception with, as the
// name rf.mode uses.
//
// Exported for the sweep, which builds an engine of its own per cell and had
// no way to ask. It ran every cell on the zero value - calculated - whatever
// the session was switched to, and said nothing about it.
func (s *Sim) RFModeName() string {
	if s.rfMode == "" {
		return "calculated"
	}
	return s.rfMode
}

// RFModeFor turns that name into the engine's own setting, so a caller
// building an engine outside engine.go resolves it the same way.
func RFModeFor(name string) engine.RFMode { return rfModeOf(name) }
