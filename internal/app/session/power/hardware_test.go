package power

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A node stopped and started again keeps the engine's clock and starts its
// chip's counters at zero; that is a new run, not a negative span.
func TestARestartedChipIsANewRunNotAWrappedCounter(t *testing.T) {
	before := session.HardwareSample{ChipMs: 60000, Power: firmware.RadioPower{
		RxBoostedUs: 50_000_000, CPUInstructions: 9e9, WakesWarm: 400}}
	after := session.HardwareSample{ChipMs: 90000, Power: firmware.RadioPower{
		RxBoostedUs: 2_000_000, CPUInstructions: 1e8, WakesWarm: 3}}
	if !restarted(before, after) {
		t.Fatal("counters that went back were taken as the same run")
	}
	later := after
	later.ChipMs, later.Power.RxBoostedUs = 95000, 3_000_000
	if restarted(after, later) {
		t.Error("counters going forward were taken as a restart")
	}
	if m := since(after, later); m.RxBoostedUs != 1_000_000 {
		t.Errorf("RxBoostedUs %v, want 1e6", m.RxBoostedUs)
	}
}

// A board nobody has looked at is measured from its first report all the same,
// and being measured is not having its power set.
func TestABoardIsMeasuredFromItsFirstReportNotTheFirstLook(t *testing.T) {
	wired := map[string]*wiring{}
	nodes := []scenario.Node{{Name: "Board"}, {Name: "Native"}}
	at := func(ms uint32) func(string) (session.HardwareSample, bool) {
		return func(name string) (session.HardwareSample, bool) {
			return session.HardwareSample{ChipMs: ms}, name == "Board"
		}
	}
	noteFirstReports(&session.Sim{}, wired, nodes, at(2000))
	noteFirstReports(&session.Sim{}, wired, nodes, at(3_600_000))
	if wired["Board"] == nil || wired["Board"].hwBase == nil || wired["Board"].hwBase.ChipMs != 2000 {
		t.Fatalf("the board is measured from %+v, want its report at 2000 ms", wired["Board"])
	}
	if wired["Board"].set {
		t.Error("being measured set the board's power")
	}
	if wired["Native"] != nil {
		t.Error("a node with no hardware report was given a wiring")
	}
}
