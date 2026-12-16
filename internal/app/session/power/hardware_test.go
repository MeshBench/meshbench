package power

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/firmware"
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
