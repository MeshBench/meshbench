package sweep

import (
	"context"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

func TestTheDefaultPlanOffersMoreEachTime(t *testing.T) {
	p := DefaultPlan("Ana")
	if p.Node != "Ana" || len(p.Seeds) < 3 {
		t.Fatalf("plan = %+v", p)
	}
	for i := 1; i < len(p.Arms); i++ {
		if p.Arms[i].EveryMs >= p.Arms[i-1].EveryMs {
			t.Errorf("%s offers no more than %s", p.Arms[i].Name, p.Arms[i-1].Name)
		}
	}
}

// Naming the node leaves the selection alone: selecting it was the only way to
// choose one, and took the window off the sweep it had just started.
func TestTheNodeNamedIsSweptWhateverIsSelected(t *testing.T) {
	w := &state.World{Nodes: []state.Node{{Name: "Hill", Kind: "simple-repeater", Selected: true},
		{Name: "Ana", Kind: "companion"}, {Name: "Bo", Kind: "companion"}}}
	for _, c := range []struct {
		asked any
		want  string
	}{{map[string]any{"node": "Bo"}, "Bo"}, {nil, "Ana"}} {
		if got, err := sweptNode(w, &session.Sim{}, c.asked); err != nil || got != c.want {
			t.Errorf("%v swept %q, %v; want %q", c.asked, got, err, c.want)
		}
	}
	w.Nodes[2].Selected = true
	if got, _ := sweptNode(w, &session.Sim{}, nil); got != "Bo" {
		t.Errorf("swept %q, want the companion selected", got)
	}
	for _, name := range []string{"Cai", "Hill"} {
		if _, err := sweptNode(w, &session.Sim{}, map[string]any{"node": name}); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// A sweep of an engine with no firmware counted the messages offered and called
// it what the mesh carried: every rate twice the last, on any network at all.
func TestASweepCountsWhatRepeatersCarried(t *testing.T) {
	if testing.Short() {
		t.Skip("starts real firmware")
	}
	st, s := state.New(10), &session.Sim{}
	session.Register(st, s)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	go st.Run(ctx)
	if _, err := st.Do(ctx, "project.open", "../../../fixtures/fixture-fife-strict.json"); err != nil {
		t.Skip("no fixture:", err)
	}
	p := DefaultPlan("AngusOutlaw1")
	p.Arms, p.Seeds = p.Arms[1:2], p.Seeds[:2]
	m, err := run(ctx, s, p, s.Nodes(), func(int) {})
	if err != nil {
		t.Skip("this machine cannot run the published builds:", err)
	}
	offered := float64(p.ForMs / p.Arms[0].EveryMs)
	if r := m.Rows()[0]; r.Mean <= offered {
		t.Errorf("%v messages were received %v times: nothing relayed them", offered, r.Mean)
	} else {
		t.Logf("%v messages, received %v times (%v to %v)", offered, r.Mean, r.Low, r.High)
	}
}
