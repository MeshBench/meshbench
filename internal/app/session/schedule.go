// Scheduled sends and assertions.
//
// A fixture carries these, and the old workbench could edit them: add a send,
// set an assertion, run a stress ramp, snapshot a baseline. The Gio build drew
// them as two read-only tables, which is enough to see that a fixture has one
// assertion and no way at all to add a second.
package session

import (
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/fixture"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func registerSchedule(st *state.Store, s *Sim) {
	registerScheduleRemove(st, s)
	st.Handle("schedule.add", func(w *state.World, p any) (any, error) {
		node, _ := stringField(p, "node")
		if node == "" {
			return nil, fmt.Errorf("schedule.add needs a node")
		}
		to, ok := findNode(w.Nodes, node)
		if !ok {
			return nil, noSuchNode(node)
		}
		snd := state.Send{Node: node}
		if v, ok := namedNum(p, "at_ms"); ok {
			snd.AtMs = uint32(v)
		}
		if v, ok := namedNum(p, "every_ms"); ok {
			snd.EveryMs = uint32(v)
		}
		if c, ok := namedField(p, "command"); ok {
			snd.Command = strings.TrimSpace(c)
		}
		// Refused here rather than at the moment it is due: a send that can
		// say nothing used to be taken, and failed on every repeat in a line
		// at the foot of the window.
		if snd.Command == "" {
			return nil, badParams("schedule.add needs the command %s is to run, such as advert", node)
		}
		if fixture.SpeaksCompanion(scenario.Kind(to.Kind)) {
			if _, ok := companionCommand(snd.Command); !ok {
				return nil, badParams("%s is a companion, and %q is not one of its commands: try advert, or public followed by a message", node, snd.Command)
			}
		}
		w.Sends = append(w.Sends, snd)
		w.Say(fmt.Sprintf("%s sends at %.1f s", node, float64(snd.AtMs)/1000))
		return map[string]any{"sends": len(w.Sends)}, nil
	})

	st.Handle("schedule.clear", func(w *state.World, _ any) (any, error) {
		n := len(w.Sends)
		w.Sends = nil
		w.Say(fmt.Sprintf("cleared %d scheduled sends", n))
		return map[string]any{"cleared": n}, nil
	})

	st.Handle("assert.add", func(w *state.World, p any) (any, error) {
		kind, _ := stringField(p, "kind")
		if kind == "" {
			return nil, fmt.Errorf("assert.add needs a kind")
		}
		a := state.Assertion{Kind: kind}
		a.Node, _ = namedField(p, "node")
		if v, ok := namedNum(p, "at_least"); ok {
			a.AtLeast = int(v)
		}
		if v, ok := namedNum(p, "at_most"); ok {
			a.AtMost = int(v)
		}
		if v, ok := namedNum(p, "max_pct"); ok {
			a.MaxPct = v
		}
		if v, ok := namedNum(p, "within_ms"); ok {
			a.WithinMs = uint32(v)
		}
		w.Assertions = append(w.Assertions, a)
		w.Say("assertion added: " + kind)
		return map[string]any{"assertions": len(w.Assertions)}, nil
	})

	// Reported per assertion rather than as one verdict, because "it failed"
	// without which one is a starting point rather than an answer.
	st.Handle("assert.check", func(w *state.World, _ any) (any, error) {
		if len(w.Assertions) == 0 {
			return nil, fmt.Errorf("this scenario carries no assertions")
		}
		results := make([]map[string]any, 0, len(w.Assertions))
		passed := 0
		for _, a := range w.Assertions {
			ok, got, want := s.checkAssertion(w, a)
			if ok {
				passed++
			}
			results = append(results, map[string]any{
				"kind": a.Kind, "node": a.Node, "pass": ok,
				"got": got, "want": want,
			})
		}
		w.Say(fmt.Sprintf("%d of %d assertions pass", passed, len(w.Assertions)))
		return map[string]any{
			"passed": passed, "total": len(w.Assertions), "results": results,
		}, nil
	})
}
