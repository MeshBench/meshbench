package session

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Everything here was accepted: a latitude of 560, 900 dBm, a mast nine
// kilometres high and a node with no name, each with links worked out for it.
func TestImpossibleValuesAreRefused(t *testing.T) {
	st, ctx := bulkSession(t, "a", "b")
	place := func(change map[string]any) map[string]any {
		p := map[string]any{"name": "c", "lat": 56.0, "lon": -3.0}
		for k, v := range change {
			p[k] = v
		}
		return p
	}
	for _, c := range []struct {
		verb string
		p    map[string]any
	}{
		{"nodes.place", place(map[string]any{"lat": 560.0})},
		{"nodes.place", place(map[string]any{"tx_dbm": 900.0})},
		{"nodes.place", place(map[string]any{"height_m": 9000.0})},
		{"nodes.place", place(map[string]any{"name": "  "})},
		{"nodes.place", place(map[string]any{"name": strings.Repeat("x", 5000)})},
		{"nodes.place", place(map[string]any{"kind": "gateway"})},
		{"rf.excess_loss", map[string]any{"db": "abc"}},
		{"sim.speed", map[string]any{"factor": -4.0}},
		{"sim.speed", map[string]any{"factor": "fast"}},
		{"sim.run", map[string]any{"for_ms": -1.0}},
		{"terrain.cache", map[string]any{"gb": -2.0}},
		{"nodes.regions", map[string]any{"nodes": []any{"nobody"}, "regions": []any{"sco"}}},
		{"node.rename", map[string]any{"node": "a", "to": "b"}},
	} {
		if v, err := st.Do(ctx, c.verb, c.p); err == nil {
			t.Errorf("%s took %v and answered %v", c.verb, c.p, v)
		}
	}
	if n := len(nodeNames(t, st, ctx)); n != 2 {
		t.Errorf("%d nodes after refusals, not the 2 there were", n)
	}
}

// Regions meant for one named node went to all of them.
func TestRegionsGoToTheNamedNodesAlone(t *testing.T) {
	st, ctx := bulkSession(t, "a", "b", "c")
	ask(t, st, ctx, "nodes.regions", map[string]any{"nodes": []any{"a", "c"}, "regions": []any{"sco"}})
	for _, n := range st.Snapshot().Nodes {
		if want := n.Name != "b"; (len(n.Regions) > 0) != want {
			t.Errorf("%s holds %v", n.Name, n.Regions)
		}
	}
}

func TestADeletedNodeComesBackWhole(t *testing.T) {
	st, ctx := bulkSession(t, "a", "b", "c")
	ask(t, st, ctx, "nodes.regions", map[string]any{"node": "b", "regions": []any{"sco"}})
	ask(t, st, ctx, "nodes.delete", map[string]any{"node": "b"})
	ask(t, st, ctx, "nodes.undelete", nil)
	i := -1
	for k, n := range st.Snapshot().Nodes {
		if n.Name == "b" {
			i = k
		}
	}
	if i < 0 || len(st.Snapshot().Nodes[i].Regions) != 1 {
		t.Fatalf("b did not come back as it was: %+v", st.Snapshot().Nodes)
	}
	if _, err := st.Do(ctx, "nodes.undelete", nil); err == nil {
		t.Error("an undo with nothing left to undo said it worked")
	}
}

// One slipped comma cost somebody every setting they had chosen: the file
// could not be read, only a terminal was told, and the next change wrote the
// defaults over it.
func TestDamagedSettingsAreKeptAndSaid(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("APPDATA", d)
	path := (&Sim{}).prefsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	const broken = `{"tile_cache_gb": 4,,}`
	if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	st, _ := Boot(Options{Headless: true})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.Run(ctx)
	kept, err := os.ReadFile(path + ".damaged")
	if err != nil || string(kept) != broken {
		t.Errorf("the old file was not kept: %q, %v", kept, err)
	}
	said, _ := ask(t, st, ctx, "warnings.list", nil)["warnings"].([]state.Warning)
	if len(said) != 1 || !strings.Contains(said[0].Text, "kept as") {
		t.Errorf("the window was told %+v", said)
	}
}

// Every speed the window offers, its fastest included. A limit set below them
// turned "as fast as it can" into a refusal.
func TestEverySpeedTheWindowOffersIsTaken(t *testing.T) {
	st, ctx := bulkSession(t, "a")
	for _, f := range []float64{0.5, 1, 256, 1024, 6000} {
		ask(t, st, ctx, "sim.speed", map[string]any{"factor": f})
		if got := SpeedFactor(st.Snapshot().StepMs); got != f {
			t.Errorf("asked for %gx, running at %gx", f, got)
		}
	}
}

// Opening a network selected its first node, and any change to it selected
// that one again whatever the person had picked.
func TestTheSelectionIsThePersonsOwn(t *testing.T) {
	st, ctx := bulkSession(t, "a", "b")
	picked := func() (out []string) {
		for _, n := range st.Snapshot().Nodes {
			if n.Selected {
				out = append(out, n.Name)
			}
		}
		return out
	}
	if got := picked(); len(got) != 0 {
		t.Errorf("%v selected before anybody chose", got)
	}
	ask(t, st, ctx, "nodes.select", map[string]any{"node": "b"})
	ask(t, st, ctx, "nodes.place", map[string]any{"name": "c", "lat": 56.0, "lon": -3.0})
	if got := picked(); len(got) != 1 || got[0] != "b" {
		t.Errorf("after placing another, %v is selected, not b", got)
	}
	ask(t, st, ctx, "node.rename", map[string]any{"node": "b", "to": "d"})
	if got := picked(); len(got) != 1 || got[0] != "d" {
		t.Errorf("after renaming it, %v is selected, not d", got)
	}
}
