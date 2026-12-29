package power

import (
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func TestChargeStartsFromWhereItWasSet(t *testing.T) {
	sp := session.Supply{Battery: session.DefaultBattery(), NoPanel: true}
	wr := &wiring{clock: noonClock}
	const hour = 3.6e6
	if got := run(sp, wr, scenario.Node{}, 0, 10).SoC; got != 1 {
		t.Fatalf("a pack nobody set starts at %.2f, want full", got)
	}
	if ok, err := applyCharge(map[string]any{"charge_pct": 4.0}, wr, 5*hour); !ok || err != nil {
		t.Fatalf("charge_pct 4: %v, %v", ok, err)
	}
	if got := run(sp, wr, scenario.Node{}, 5*hour, 10).SoC; got != 0.04 {
		t.Errorf("just set to 4%%, the pack holds %.4f", got)
	}
	used := 0.04 - run(sp, wr, scenario.Node{}, 6*hour, 10).SoC
	if want := 10 / sp.Battery.CapacityMAh; used < want*0.99 || used > want*1.01 {
		t.Errorf("an hour at 10 mA took %.5f of the pack, want %.5f", used, want)
	}
	if _, err := applyCharge(map[string]any{"charge_pct": 101.0}, wr, 0); err == nil {
		t.Error("101% was taken")
	}
}

func TestTheConsoleCableIsInUnlessPulledOut(t *testing.T) {
	wr := &wiring{clock: noonClock}
	if cableWord(wr) != "in" {
		t.Error("a board starts with its console cable out")
	}
	if _, err := applyWiring(map[string]any{"console_cable": "out"}, wr); err != nil || cableWord(wr) != "out" {
		t.Errorf("pulled out, the cable is %s (%v)", cableWord(wr), err)
	}
	if _, err := applyWiring(map[string]any{"console_cable": "maybe"}, wr); err == nil {
		t.Error("a cable that is maybe in was taken")
	}
}

func noonClock(ms float64) time.Time {
	return time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC).Add(time.Duration(ms) * time.Millisecond)
}
