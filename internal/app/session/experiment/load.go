package experiment

import (
	"context"
	"errors"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

const (
	// loadSendAtMs leaves the firmware time to start and be set up, and
	// loadDrainMs the last messages time to finish crossing the mesh.
	loadSendAtMs = 50_000
	loadDrainMs  = 20_000
)

// Running reports whether an experiment has the network.
func Running(s *session.Sim) bool {
	e := matrixOf(s)
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.running
}

// Load is one sender offering a message every everyMs for forMs, on the real
// firmware every node is pinned to, and how many receptions those messages came
// to: one for each node each message reached.
func Load(ctx context.Context, s *session.Sim, sender string, everyMs, forMs uint32,
	seed uint64, nodes []scenario.Node) (int, error) {
	e := newExperiment()
	e.Senders, e.Seeds = []string{sender}, []uint64{seed}
	e.SendAtMs, e.RunForMs = loadSendAtMs, loadSendAtMs+forMs+loadDrainMs
	arm := session.ExpArm{Label: fmt.Sprintf("every %4d ms", everyMs), EveryMs: everyMs, ForMs: forMs}
	e.Arms = []session.ExpArm{arm}
	r := runArm(ctx, s, e, arm, seed, nodes)
	if r.Err != "" {
		return 0, errors.New(r.Err)
	}
	return r.FromBurst, nil
}
