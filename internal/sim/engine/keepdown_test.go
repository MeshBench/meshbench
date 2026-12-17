package engine_test

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A node kept down is left alone by a start of every node, and a node let go
// is started again. The build named here does not exist and the context is
// already over, so any attempt to start the node fails: the attach
// succeeding is the proof it never tried.
func TestANodeKeptDownIsLeftDownByAStartOfEveryNode(t *testing.T) {
	e := engine.New(flat{100}, engine.Config{FreqMHz: 869.618, SF: 8, BandwidthHz: 62500, CodingRate: 4, StepMs: 10, Seed: 1})
	defer func() { _ = e.Close() }()
	e.Add(scenario.Node{
		Name: "R", Kind: scenario.SimpleRepeater,
		Firmware: scenario.FirmwareRef{Version: "v0.0.0-no-such-build"},
	}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	e.KeepDown("R", true)
	if !e.IsKeptDown("R") || e.KeptDown() != 1 {
		t.Fatalf("held: IsHeld=%v Held=%d", e.IsKeptDown("R"), e.KeptDown())
	}
	if err := e.AttachNative(ctx, 1); err != nil {
		t.Fatalf("a start of every node tried the kept-down one: %v", err)
	}
	e.KeepDown("R", false)
	if e.AttachNative(ctx, 1) == nil {
		t.Fatal("a node let go was not started")
	}
}

// A node that is off - stopped, or out of power - hears nothing, in either
// physics: a flat relay that still "received" every packet read as a relay
// that heard and chose not to pass anything on.
func TestANodeKeptDownHearsNothing(t *testing.T) {
	for _, mode := range []engine.RFMode{engine.RFCalculated, engine.RFWaveform} {
		e := engine.New(flat{100}, engine.Config{StepMs: 10, RFMode: mode})
		e.Add(node("a", 56.700, -3.900, 22), nil)
		e.Add(node("b", 56.710, -3.900, 22), nil)
		e.KeepDown("b", true)
		e.Inject(0, []byte("a short message"))
		if err := e.Run(context.Background(), 3000); err != nil {
			t.Fatal(err)
		}
		for _, ev := range e.Events() {
			if ev.Kind == "rx" && ev.To == "b" {
				t.Errorf("mode %v: a node that is off received %+v", mode, ev)
			}
		}
	}
}
