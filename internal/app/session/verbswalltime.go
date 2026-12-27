// What date and time the bench stands for, and setting it.
package session

import (
	"fmt"
	"strings"
	"time"
	// A place's hours are looked up by name, and Windows has no list of its
	// own for that.
	_ "time/tzdata"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/proto"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// publishClock puts the clock where the interface reads it.
func (s *Sim) publishClock(w *state.World) {
	now := uint32(0)
	if s.eng != nil {
		now = s.eng.NowMs()
	}
	w.Clock = state.Clock{ZeroUnixMs: s.runTime().UnixMilli() - int64(now), Zone: s.clock.place()}
}

// clockForms are the ways a date and time may be written without a zone.
var clockForms = []string{"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"}

// readClock reads a date and time: one that names its own offset as it says,
// and any other in the place given.
func readClock(v string, in *time.Location) (time.Time, error) {
	if at, err := time.Parse(time.RFC3339, v); err == nil {
		return at.UTC(), nil
	}
	for _, form := range clockForms {
		if at, err := time.ParseInLocation(form, v, in); err == nil {
			return at.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("%q is not a date and time: want one like 2026-12-21 18:30", v)
}

// clockFloor is the date MeshCore's own clock starts from: it takes nothing
// earlier.
var clockFloor = time.Date(2024, 5, 15, 20, 50, 0, 0, time.UTC)

func registerWallTime(st *state.Store, s *Sim) {
	st.Handle("sim.clock", func(w *state.World, p any) (any, error) {
		if zone, ok := namedField(p, "zone"); ok {
			if _, err := time.LoadLocation(zone); err != nil || strings.EqualFold(zone, "local") {
				return nil, fmt.Errorf("%q is not a place with a known time: want one like Europe/London", zone)
			}
			if zone == "UTC" {
				zone = ""
			}
			s.clock.setPlace(zone)
		}
		if v, ok := stringField(p, "at"); ok && v != "" {
			in := time.UTC
			if local, _ := boolField(p, "local"); local {
				in = s.placeTime()
			}
			at, err := readClock(v, in)
			if err != nil {
				return nil, err
			}
			if err := s.setTime(at); err != nil {
				return nil, err
			}
			w.Say("the bench's clock says " + at.Format("2 January 2006, 15:04") + " UTC")
		}
		s.publishClock(w)
		now, start := s.runTime(), s.clock.startsAt()
		out := map[string]any{"now": now.Format(time.RFC3339), "starts": start.Format(time.RFC3339),
			"now_ms": w.NowMs, "zone": s.clock.place(), "local": ""}
		if s.clock.place() != "" {
			out["local"] = now.In(s.placeTime()).Format(time.RFC3339)
		}
		return out, nil
	})
}

// placeTime is the chosen place's hours, and UTC where none is chosen.
func (s *Sim) placeTime() *time.Location {
	in, err := time.LoadLocation(s.clock.place())
	if err != nil {
		return time.UTC
	}
	return in
}

// setTime makes now this date and time. Before a run it is when the run
// starts. During one the clock is put forward and every node is told, and it
// is never put back: MeshCore refuses an earlier time, so the nodes would keep
// the later one and drop each other's messages as old.
func (s *Sim) setTime(at time.Time) error {
	if at.Before(clockFloor) {
		return fmt.Errorf("MeshCore's own clock starts on 15 May 2024, so the bench's cannot be earlier")
	}
	ms, up := uint32(0), s.anyFirmwareUp()
	if s.eng != nil {
		ms = s.eng.NowMs()
	}
	by := at.Sub(s.runTime())
	if (ms > 0 || up) && by < 0 {
		return control.WithCode(control.Conflict, fmt.Errorf("the nodes' clocks are already past that, and MeshCore does not put a clock back: start the run again to use an earlier time"))
	}
	if ms == 0 {
		s.clock.setStart(at)
	} else {
		s.clock.jump(ms, by)
	}
	if s.eng != nil {
		s.eng.MoveClock(by)
	}
	if up {
		s.tellTime()
	}
	return nil
}

func (s *Sim) anyFirmwareUp() bool {
	if s.eng == nil {
		return false
	}
	for _, n := range s.nodes {
		if en, ok := s.eng.NodeByName(n.Name); ok && s.eng.FirmwareOf(en) != nil {
			return true
		}
	}
	return false
}

// tellTime sets every running node's own clock to the run's. A companion takes
// it from whatever is connected to it, and one with nothing connected takes it
// when something is.
func (s *Sim) tellTime() {
	at := s.runTime()
	for _, n := range s.nodes {
		en, ok := s.eng.NodeByName(n.Name)
		if !ok || s.eng.FirmwareOf(en) == nil {
			continue
		}
		if n.Kind == scenario.Companion {
			_ = s.compFrame(n.Name, proto.SetDeviceTime(uint32(at.Unix())))
			continue
		}
		_ = s.eng.FirmwareOf(en).Bridge.TypeLine(fmt.Sprintf("time %d", at.Unix()))
	}
}
