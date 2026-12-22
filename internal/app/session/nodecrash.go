package session

import (
	"context"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// crashOf is what a running node's console has said about crashing, for a
// backend that watches its console.
func (s *Sim) crashOf(name string, backend any) *state.NodeCrash {
	b, ok := backend.(interface {
		Crash() (firmware.Crash, string)
	})
	if !ok {
		return nil
	}
	c, fix := b.Crash()
	if c.Count == 0 {
		return nil
	}
	out := &state.NodeCrash{Count: c.Count, Last: c.Last, Reason: c.Reason, Fix: fix}
	if b, ok := s.before[name]; ok {
		out.Before = b.Describe()
	}
	return out
}

// fixWhat is each fix as the page and the refusal say it.
var fixWhat = map[string]string{
	emulated.FixCoprocAtReset: "turn the floating point unit on at reset for its build",
}

// registerApplyFix makes the fix a crashed node's row names: stop it, change
// what the fix changes, start it again.
func registerApplyFix(st *state.Store, s *Sim) {
	st.Handle("node.apply_fix", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "node")
		if name == "" {
			return nil, badParams("node.apply_fix needs a node")
		}
		spec, ok := s.nodeByName(name)
		if !ok {
			return nil, noSuchNode(name)
		}
		fix := ""
		for _, n := range w.Stats {
			if n.Name == name && n.Crash != nil {
				fix = n.Crash.Fix
			}
		}
		if fix == "" {
			return nil, fmt.Errorf("%s has not crashed in a way the workbench knows a fix for", name)
		}
		path, err := imagePath(spec)
		if err != nil {
			return nil, err
		}
		if err := s.stopNode(name); err != nil {
			return nil, err
		}
		set := firmware.LoadBuildSettings(path)
		set.CoprocAtReset = true
		if err := firmware.SaveBuildSettings(path, set); err != nil {
			return nil, err
		}
		if err := s.startNode(context.Background(), name, w.Seed); err != nil {
			return nil, err
		}
		// What it was told when it first started went with the crash.
		provisionAll(s.eng, []scenario.Node{spec}, s.provisionLines)
		w.Stats = s.nodeStats(w.Events)
		w.Say(name + ": " + fixWhat[fix] + ", and started again")
		return map[string]any{"node": name, "fix": fix, "restarted": true}, nil
	})
}

// registerPreviousFirmware puts a node back on the build it ran before.
func registerPreviousFirmware(st *state.Store, s *Sim) {
	st.Handle("node.previous_firmware", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "node")
		if _, ok := s.nodeByName(name); !ok {
			return nil, noSuchNode(name)
		}
		b, ok := s.before[name]
		if !ok {
			return nil, fmt.Errorf("%s has only had the one build since this network was opened", name)
		}
		if err := s.Reflash(context.Background(), st, name, b, w.Seed); err != nil {
			return nil, err
		}
		s.publishCards(w)
		w.Say(name + ": going back to " + b.Describe())
		return map[string]any{"node": name, "version": b.Version, "board": b.Board, "role": b.Role}, nil
	})
}

// imagePath is the file a node's board image is, where its settings sit.
func imagePath(n scenario.Node) (string, error) {
	board, err := hw.BoardByName(n.Firmware.Board)
	if err != nil {
		return "", err
	}
	img, err := engine.BoardImageSpec(n, board)
	if err != nil {
		return "", err
	}
	return engine.LocateBoardImage(img, nil)
}
