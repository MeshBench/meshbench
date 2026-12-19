package engine_test

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A pinned link answers with the measured figure, whichever end asks, before
// the cache and without the excess term; the pairs it does not name are still
// modelled.
func TestAPinnedLinkReplacesTheModel(t *testing.T) {
	e := engine.New(flat{100}, engine.Config{
		StepMs: 10, Seed: 4417, ExcessPathLossDB: 6,
		PinnedLinks: []scenario.PinnedLink{{A: "lucklaw", B: "pole", LossDB: 151.5}},
	})
	e.Add(node("pole", 56.20, -3.16, 22), nil)
	e.Add(node("west lomond", 56.246, -3.295, 22), nil)
	e.Add(node("lucklaw", 56.383, -2.943, 22), nil)

	if got := e.PinnedLinkCount(); got != 1 {
		t.Fatalf("%d pinned pairs, want 1", got)
	}
	for _, ab := range [][2]int{{0, 2}, {2, 0}} {
		l, ok := e.PathLossForTest(ab[0], ab[1])
		if !ok || l != 151.5 {
			t.Fatalf("pair %v: %.2f dB (ok=%v), want the pinned 151.5", ab, l, ok)
		}
	}
	modelled, ok := e.PathLossForTest(0, 1)
	if !ok || modelled == 151.5 {
		t.Fatalf("an unpinned pair answered %.2f dB (ok=%v): the pin leaked", modelled, ok)
	}
	before := e.LiveProfiles()
	_, _ = e.PathLossForTest(0, 2)
	if e.LiveProfiles() != before {
		t.Fatal("a pinned pair walked a terrain profile")
	}
}

// A primed matrix, which is how a GPU warm fills the cache, does not put a
// modelled figure in front of a measured one.
func TestAPrimedMatrixDoesNotOverrideAPin(t *testing.T) {
	e := engine.New(flat{100}, engine.Config{
		StepMs: 10, Seed: 4417,
		PinnedLinks: []scenario.PinnedLink{{A: "a", B: "b", LossDB: 140}},
	})
	e.Add(node("a", 56.20, -3.16, 22), nil)
	e.Add(node("b", 56.23, -3.10, 22), nil)
	if n := e.PrimeLinks(2, []float32{0, 99, 99, 0}, -1); n != 1 {
		t.Fatalf("primed %d pairs, want 1", n)
	}
	if l, _ := e.PathLossForTest(0, 1); l != 140 {
		t.Fatalf("%.2f dB after a prime, want the pinned 140", l)
	}
}

// Pins changed on a running engine take effect at once, without a rebuild:
// a new pin, a changed one, and one taken away (back on the model).
func TestPinsChangeInPlace(t *testing.T) {
	e := engine.New(flat{100}, engine.Config{
		StepMs: 10, Seed: 4417,
		PinnedLinks: []scenario.PinnedLink{{A: "a", B: "b", LossDB: 140}},
	})
	e.Add(node("a", 56.20, -3.16, 22), nil)
	e.Add(node("b", 56.23, -3.10, 22), nil)
	e.Add(node("c", 56.26, -3.04, 22), nil)

	e.SetPinnedLinks([]scenario.PinnedLink{{A: "a", B: "b", LossDB: 120}, {A: "c", B: "b", LossDB: 200}})
	if l, _ := e.PathLossForTest(0, 1); l != 120 {
		t.Fatalf("a-b is %.1f dB after the change, want 120", l)
	}
	if l, _ := e.PathLossForTest(2, 1); l != 200 {
		t.Fatalf("b-c is %.1f dB after the change, want 200", l)
	}
	e.SetPinnedLinks(nil)
	if l, ok := e.PathLossForTest(0, 1); !ok || l == 120 {
		t.Fatalf("a-b stayed pinned after the pin was taken away: %.1f", l)
	}
	if e.PinnedLinkCount() != 0 {
		t.Fatal("pins left behind")
	}
}
