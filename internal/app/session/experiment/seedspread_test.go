package experiment

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// The report told somebody to add seeds when every seed had returned the same
// numbers. A cell runs the calculated model - engine.Config's zero RFMode -
// and nothing on that path is drawn per reception: the noise floor is the
// thermal figure for a bandwidth and a noise figure, and MeshCore's own relay
// delay is a function of the score and the airtime with no RNG in it. So the
// seed reaches every node correctly and has nothing to perturb, and the advice
// sent people to spend machine time on a number that cannot move.
func TestTheAdviceDoesNotSendSomebodyToAddSeeds(t *testing.T) {
	if strings.Contains(seedsCannotSeparate, "Add senders or seeds") {
		t.Error("the advice still offers seeds as a remedy")
	}
	if !strings.Contains(seedsCannotSeparate, "Add senders") {
		t.Errorf("the advice does not name what does help: %q", seedsCannotSeparate)
	}
	if !strings.Contains(seedsCannotSeparate, "nothing is drawn per packet") {
		t.Errorf("the advice does not say why seeds cannot help: %q", seedsCannotSeparate)
	}
}

// One draw is reported as one draw, ahead of anything about spreads.
func TestOneSeedIsReportedAsOneDraw(t *testing.T) {
	e := &experiment{
		Seeds:   []uint64{9001},
		Arms:    []session.ExpArm{{Label: "a"}, {Label: "b"}},
		results: []Result{{Arm: "a"}, {Arm: "b"}},
	}
	if got := e.notAResultYet(); !strings.Contains(got, "one draw") {
		t.Errorf("one seed reported as %q", got)
	}
}

// The advice names the mode, because it is only true in one of them: waveform
// draws its receiver noise per packet-receiver pair from the same seed, so a
// sweep in that mode has a spread the seeds genuinely produce.
func TestTheAdviceNamesTheModeAndTheWayOut(t *testing.T) {
	if !strings.Contains(seedsCannotSeparate, "calculated mode") {
		t.Errorf("the advice does not say which mode it is about: %q", seedsCannotSeparate)
	}
	if !strings.Contains(seedsCannotSeparate, "waveform") {
		t.Errorf("the advice does not offer the mode that does separate: %q",
			seedsCannotSeparate)
	}
}

// A run already in waveform mode was told to switch to waveform mode.
func TestIdenticalSeedsInWaveformAreNotToldToSwitchToWaveform(t *testing.T) {
	e := &experiment{
		Arms:     []session.ExpArm{{Label: "a"}, {Label: "b"}},
		Seeds:    []uint64{1, 2},
		waveform: true,
		results: []Result{
			{Arm: "a", Seed: 1, RX: 10, Firmware: 3}, {Arm: "a", Seed: 2, RX: 10, Firmware: 3},
			{Arm: "b", Seed: 1, RX: 12, Firmware: 3}, {Arm: "b", Seed: 2, RX: 14, Firmware: 3},
		},
	}
	got := e.notAResultYet()
	if !strings.Contains(got, "same numbers") {
		t.Fatalf("identical seeds not reported: %q", got)
	}
	if strings.Contains(got, "switch the RF mode") || !strings.Contains(got, "waveform mode, where each seed") {
		t.Errorf("the advice ignores the mode that ran: %q", got)
	}
}
