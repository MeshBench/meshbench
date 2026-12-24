package session

import (
	"context"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// An engine carries the whole record of its run. Something left pointing at
// the old one after a reset holds that record too, which on a busy network is
// hundreds of megabytes nobody can reach.
func TestAResetLetsTheOldRunGo(t *testing.T) {
	st := state.New(10)
	s := &Sim{gpuAsked: true}
	Register(st, s)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.Run(ctx)
	s.build([]scenario.Node{repeaterNode("Alpha"), repeaterNode("Beta")}, 869.618)
	s.warm(st, 2)
	waitWarmed(t, s, "initial warm")
	old := weak.Make(s.eng)
	s.startedFor = old

	if _, err := st.Do(ctx, "sim.reset", nil); err != nil {
		t.Fatal(err)
	}
	waitWarmed(t, s, "warm after sim.reset")
	for range 100 {
		runtime.GC()
		if old.Value() == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the engine before the reset is still held")
}
