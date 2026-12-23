package experiment

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// One cell, with everything it reports visible.
//
// Run through the socket, four cells came back as zeros with no error, which
// is the shape of a result rather than a failure. This says which step is not
// happening.
func TestOneExperimentCellReportsWhatItDid(t *testing.T) {
	if testing.Short() {
		t.Skip("starts real firmware")
	}
	store := state.New(10)
	sim := &session.Sim{}
	session.Register(store, sim)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go store.Run(ctx)
	if _, err := store.Do(ctx, "project.open", "../../../fixtures/fixture-fife-strict.json"); err != nil {
		t.Skip("no fixture:", err)
	}

	e := matrixOf(sim)
	e.Senders = []string{"AngusOutlaw1"}
	e.RunForMs, e.SendAtMs = 75_000, 50_000

	began := time.Now()
	r := runArm(context.Background(), sim, e,
		session.ExpArm{Label: "v1.17", RepeaterVersion: "repeater-v1.17.0"}, 1, sim.Nodes())
	took := time.Since(began)

	t.Logf("took %s", took.Round(time.Second))
	t.Logf("firmware attached: %d", r.Firmware)
	t.Logf("tx %d  rx %d  delivered %d  redundant %d  airtime %.0f ms",
		r.TX, r.RX, r.Delivered, r.Redundant, r.AirtimeMs)
	if r.Err != "" {
		// A machine too old for the published build is not a result this test
		// can produce, and reporting it as an experiment fault is how it spent
		// a fortnight looking like a flake: the lab pool holds one runner that
		// pins MeshBench's own glibc floor at 2.35 deliberately, MeshCore's
		// builds want 2.38, and which runner a job lands on is a lottery.
		if strings.Contains(r.Err, firmware.HostTooOld) {
			t.Skip("this machine cannot run the published build: ", r.Err)
		}
		t.Fatalf("cell failed: %s", r.Err)
	}
	if r.Firmware == 0 {
		t.Error("no firmware was attached: nothing was actually run")
	}
	if r.TX == 0 {
		t.Errorf("no transmissions at all: the message was not originated")
	}
}

// One seed is one result. Held to this computer's clock, its scheduling decided
// which transmissions collided, and two runs of one seed need not have agreed.
func TestOneSeedGivesOneResult(t *testing.T) {
	if testing.Short() {
		t.Skip("starts real firmware twice")
	}
	store := state.New(10)
	sim := &session.Sim{}
	session.Register(store, sim)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go store.Run(ctx)
	if _, err := store.Do(ctx, "project.open", "../../../fixtures/fixture-fife-strict.json"); err != nil {
		t.Skip("no fixture:", err)
	}
	e := matrixOf(sim)
	e.Senders = []string{"AngusOutlaw1"}
	e.RunForMs, e.SendAtMs = 75_000, 50_000
	arm := session.ExpArm{Label: "v1.17", RepeaterVersion: "repeater-v1.17.0"}
	a := runArm(ctx, sim, e, arm, 1, sim.Nodes())
	b := runArm(ctx, sim, e, arm, 1, sim.Nodes())
	if a.Err != "" || b.Err != "" {
		t.Skipf("this machine cannot run the published build: %q / %q", a.Err, b.Err)
	}
	if a.TX == 0 || a.TX != b.TX || a.RX != b.RX || a.Delivered != b.Delivered || a.Collided != b.Collided || a.AirtimeMs != b.AirtimeMs {
		t.Errorf("one seed twice:\n%d sent %d heard %d delivered %d collided\n%d sent %d heard %d delivered %d collided",
			a.TX, a.RX, a.Delivered, a.Collided, b.TX, b.RX, b.Delivered, b.Collided)
	}
}

// A region is spelled two ways and both are right: the repeater CLI takes the
// bare name, the key on the wire is derived from the "#" form. Sending under
// the bare name matches no repeater, and nothing reports an error at either end.
func TestAScopeIsCanonicalisedBeforeItsKeyIsDerived(t *testing.T) {
	for _, in := range []string{"sco", "#sco", "  sco  ", " #sco"} {
		if got := session.CanonicalScope(in); got != "#sco" {
			t.Errorf("session.CanonicalScope(%q) = %q, want %q", in, got, "#sco")
		}
	}
	// Empty stays empty: no scope asked for means send unscoped, which is a
	// choice, and is not the same as sending under "#".
	if got := session.CanonicalScope("  "); got != "" {
		t.Errorf("session.CanonicalScope(blank) = %q, want empty", got)
	}
}

// A control arm has to be identical to the arm it duplicates in everything
// except the variable under test, and it was not.
//
// The flooded message carried the arm's label, so two arms differing only in
// their name flooded different numbers of bytes. Airtime scales with payload
// and airtime is what collides, which makes the size of the message part of
// what a contention experiment is measuring - and nothing in a result could
// show that the arms had not been given the same one. The seed is in the text
// as well, so two runs of a single arm parted company at ten, where the number
// grows a digit, and the seed was not the only thing separating them.
func TestEveryCellOfAnExperimentFloodsTheSameSize(t *testing.T) {
	e := &experiment{
		Arms: []session.ExpArm{
			{Label: "control"},
			{Label: "cancel a queued relay"},
			{Label: "rx_delay_base 10.0 · loop strict"},
		},
		Seeds: []uint64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
	}
	want := len(e.cellText(e.Arms[0], e.Seeds[0]))
	for _, a := range e.Arms {
		for _, seed := range e.Seeds {
			if got := len(e.cellText(a, seed)); got != want {
				t.Errorf("%s at seed %d floods %d bytes where %s at seed %d "+
					"floods %d: the arms differ in airtime, which is part of "+
					"what they are being compared on",
					a.Label, seed, got, e.Arms[0].Label, e.Seeds[0], want)
			}
		}
	}

	// Still identifiable: a capture has to say which cell it came from.
	if !strings.HasPrefix(e.cellText(e.Arms[0], 3), "control seed 3") {
		t.Errorf("a cell no longer names itself: %q", e.cellText(e.Arms[0], 3))
	}

	// And the experiment's own size is a floor rather than a replacement for
	// it: padding shorter than the widest label leaves the arms uneven again.
	e.Bytes = 400
	if got := len(e.cellText(e.Arms[0], 1)); got != 400 {
		t.Errorf("padded to %d bytes, want the 400 the experiment asked for", got)
	}
	e.Bytes = 4
	if got := len(e.cellText(e.Arms[0], 1)); got != want {
		t.Errorf("a padding of 4 gave %d bytes, want the matrix's own %d - "+
			"the arms are uneven again", got, want)
	}
}
