package experiment

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
)

func branchAgainstRelease(redundant [3]int) *experiment {
	e := &experiment{
		Arms:  []session.ExpArm{{Label: "v1.19.0"}, {Label: "dev"}},
		Seeds: []uint64{1, 2, 3},
	}
	for i, rx := range []int{12, 13, 13} {
		e.results = append(e.results, Result{Arm: "v1.19.0", Seed: uint64(i + 1), TX: 14, RX: rx, Redundant: 4})
	}
	for i, rx := range []int{11, 13, 12} {
		e.results = append(e.results, Result{Arm: "dev", Seed: uint64(i + 1), TX: 14, RX: rx, Redundant: redundant[i]})
	}
	return e
}

// The first arm is what the others are measured against. By name, "dev" came
// first and the release was reported as the change.
func TestTheVerdictMeasuresAgainstTheFirstArm(t *testing.T) {
	e := branchAgainstRelease([3]int{3, 3, 3})
	if v := e.verdict(); !strings.HasPrefix(v, "dev changed redundant relays by -25.0% against v1.19.0") {
		t.Errorf("the verdict reads %q", v)
	}
	// And nothing beside it calls the same finding luck.
	if w := e.notAResultYet(); w != "" {
		t.Errorf("a difference every seed agrees on is warned about: %q", w)
	}
}

// A figure is held to how much its own runs vary, not to how much another's do.
func TestAChangeInsideItsOwnRunsIsNotReported(t *testing.T) {
	e := branchAgainstRelease([3]int{0, 4, 5})
	if v := e.verdict(); !strings.HasPrefix(v, "No difference worth reporting") {
		t.Errorf("the verdict reads %q", v)
	}
	if w := e.notAResultYet(); !strings.Contains(w, "could be luck") {
		t.Errorf("the warning reads %q", w)
	}
}

func TestOneRunEachIsNotAVerdict(t *testing.T) {
	e := branchAgainstRelease([3]int{3, 3, 3})
	e.results = []Result{e.results[0], e.results[3]}
	if v := e.verdict(); !strings.Contains(v, "could be the seed") {
		t.Errorf("the verdict reads %q", v)
	}
}

// How far the message got is what an experiment is run for, so where the arms
// really differ on it the verdict says so, however much a smaller figure moved.
func TestTheVerdictLeadsWithDeliveries(t *testing.T) {
	e := branchAgainstRelease([3]int{40, 41, 42})
	for i := range e.results {
		e.results[i].Delivered = 10
		if e.results[i].Arm == "dev" {
			e.results[i].Delivered = 13
		}
	}
	if v := e.verdict(); !strings.HasPrefix(v, "dev changed unique deliveries by +30.0%") {
		t.Errorf("the verdict reads %q", v)
	}
}

// Draws that range widely hide nothing where the same draw goes the same way:
// the verdict and the seed-by-seed line are one judgement, not two.
func TestAGapThatOpensOnNearlyEverySeedIsReported(t *testing.T) {
	e := &experiment{Arms: []session.ExpArm{{Label: "short"}, {Label: "long"}}, Seeds: []uint64{1, 2, 3, 4, 5, 6, 7, 8}}
	short, long := []int{11, 12, 12, 11, 12, 11, 11, 11}, []int{11, 19, 17, 13, 16, 16, 17, 12}
	add := func(n int) {
		e.results = nil
		for i := range n {
			e.results = append(e.results, Result{Arm: "short", Seed: uint64(i + 1), Delivered: short[i]},
				Result{Arm: "long", Seed: uint64(i + 1), Delivered: long[i]})
		}
	}
	add(8)
	if v := e.verdict(); !strings.HasPrefix(v, "long changed unique deliveries by +33.0%") {
		t.Errorf("over eight seeds the verdict reads %q", v)
	}
	add(4)
	if v := e.verdict(); !strings.HasPrefix(v, "No difference worth reporting") {
		t.Errorf("over four seeds the verdict reads %q", v)
	}
}
