package board

import (
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// verdict is what comparing one thing came to.
//
// Four of the six are about an absence, and they are kept apart because they
// send a reader to different places: a line the firmware has not reached yet
// needs time, one nothing watches and a part nobody modelled are gaps on this
// side, and only the first two are about the firmware.
type verdict string

const (
	// isFine: found as expected.
	isFine verdict = "ok"
	// needsLook: allowed, and worth a second look before trusting a result.
	needsLook verdict = "check"
	// isFault: it cannot work like this.
	isFault verdict = "fault"
	// isWaiting: nothing to judge yet, because the node is off, still starting,
	// or has not done the thing the row is about.
	isWaiting verdict = "waiting"
	// isUnwatched: declared, and nothing reads it back.
	isUnwatched verdict = "unwatched"
	// isUnmodelled: the emulator has nothing behind this part, so nothing the
	// firmware does with it will ever show.
	isUnmodelled verdict = "unmodelled"
)

// row is one thing a node should have, beside what was found.
type row struct {
	Group    string  `json:"group"`
	Name     string  `json:"name"`
	Where    string  `json:"where,omitempty"`
	Expected string  `json:"expected"`
	Found    string  `json:"found"`
	Verdict  verdict `json:"verdict"`
	Why      string  `json:"why"`
	// See is the verb that says more or puts it right, where there is one.
	See string `json:"see,omitempty"`
}

// subject is everything a check reads, gathered once so that every row is
// about the same moment.
type subject struct {
	stat state.NodeStat
	// want is the radio the network gives this node.
	want scenario.RadioConfig
	// wantDBm is the transmit power the network gives it.
	wantDBm float64
	spec    scenario.Node
	// board is nil for a node built for this computer, which has a radio and
	// nothing else to compare.
	board *hw.Board
	// upMs is how much of the run the node has been running for.
	upMs uint32
	// switchedOff is a chip its own firmware has turned off, which leaves the
	// emulator running and the radio's last settings still on record.
	switchedOff bool
}

// settleMs is how much of the run a node has to become what it was meant to be.
// Its firmware sets the radio up a register at a time, and the network's own
// settings are typed at it after that: an emulated Heltec V3 was six seconds
// getting there, and passed through four different faults on the way.
const settleMs = 15000

// up reports a node whose radio has been given its settings, which is when an
// absence starts to mean something.
func (s subject) up() bool {
	r := s.stat.Radio
	return s.stat.Running && !s.switchedOff && r.Reported && r.FreqHz != 0
}

// idle is what a row says when there is nothing to judge yet.
func (s subject) idle() string {
	if !s.stat.Running {
		return "not running"
	}
	if s.switchedOff {
		return "switched off"
	}
	return "still starting"
}

// registerBoardCheck: whether a node's board is behaving like the board it
// says it is, one row for each thing it declares.
func registerBoardCheck(st *state.Store, s *session.Sim) {
	st.Handle("board.check", func(_ *state.World, p any) (any, error) {
		name := session.PrimaryString(p, "node")
		if name == "" {
			return nil, session.BadParams("board.check needs a node")
		}
		spec, found := s.NodeSpec(name)
		if !found {
			return nil, session.NoSuchNode(name)
		}
		if !spec.Kind.RunsFirmware() {
			return nil, session.BadParams("%s runs no firmware, so it has no board to check", name)
		}
		sub := subject{spec: spec}
		sub.want, sub.wantDBm = session.NetworkRadio(spec)
		sub.stat, _ = s.NodeStat(name)
		sub.switchedOff = s.SwitchedOff(name)
		if en, there := s.LiveEngine().NodeByName(name); there {
			sub.upMs = s.LiveEngine().RunningForMs(en)
		}
		if spec.Firmware.Board != "" {
			b, err := hw.BoardByName(spec.Firmware.Board)
			if err != nil {
				return nil, err
			}
			sub.board = &b
		}
		rows := settling(sub, rowsOf(sub))
		return map[string]any{
			"node": name, "board": spec.Firmware.Board, "running": sub.stat.Running,
			"settled": sub.up() && sub.upMs >= settleMs,
			"summary": summarise(sub, rows), "counts": countOf(rows), "rows": rows,
		}, nil
	})
}

// rowsOf is the whole check, a group at a time.
func rowsOf(s subject) []row {
	out := radioRows(s)
	if s.board == nil {
		return out
	}
	out = append(out, wiringRows(s)...)
	return append(out, partRows(s)...)
}

// settling holds back judgement on a node that has just started. What was
// found still stands, so somebody can watch it come up.
func settling(s subject, rows []row) []row {
	if s.upMs >= settleMs {
		return rows
	}
	for i := range rows {
		if v := rows[i].Verdict; v == isFault || v == needsLook {
			rows[i].Verdict, rows[i].See = isWaiting, ""
			rows[i].Why = "It has only just started, and may not have got to this yet. " + rows[i].Why
		}
	}
	return rows
}

func countOf(rows []row) map[verdict]int {
	n := map[verdict]int{isFine: 0, needsLook: 0, isFault: 0, isWaiting: 0, isUnwatched: 0, isUnmodelled: 0}
	for _, r := range rows {
		n[r.Verdict]++
	}
	return n
}

// summarise is the answer in one sentence: what is wrong, or that nothing is.
func summarise(s subject, rows []row) string {
	switch {
	case !s.stat.Running:
		return "Not running, so this is what it should have. Start it to see what it does with it."
	case s.switchedOff:
		return "Switched off by its firmware. Its battery recovering, USB power or a button wakes it."
	case !s.up():
		return "Still starting: its firmware has not set up the radio yet."
	case s.upMs < settleMs:
		return "Just started, so its settings are still arriving."
	}
	named := func(v verdict) (out []string) {
		for _, r := range rows {
			if r.Verdict == v {
				out = append(out, strings.ToLower(r.Name[:1])+r.Name[1:])
			}
		}
		return out
	}
	faults, looks := named(isFault), named(needsLook)
	switch {
	case len(faults) > 0 && len(looks) > 0:
		return fmt.Sprintf("Something is wrong with its %s. Also worth a look: %s.", list(faults), list(looks))
	case len(faults) > 0:
		return fmt.Sprintf("Something is wrong with its %s.", list(faults))
	case len(looks) > 0:
		return fmt.Sprintf("Working, with something worth a look: %s.", list(looks))
	}
	return "Everything that can be checked is as it should be."
}

// list joins names the way a sentence does.
func list(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
