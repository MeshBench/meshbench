package links_test

import (
	"strings"
	"testing"
	"time"
)

// A chain is its hops in order, each worked out as a pair is, laid end to end.
func TestAChainIsItsHopsEndToEnd(t *testing.T) {
	st, ctx, cancel := pairStore(t)
	defer cancel()
	for i, n := range []string{"One", "Two", "Three"} {
		if _, err := st.Do(ctx, "nodes.place", map[string]any{
			"name": n, "lat": 56.2 + float64(i)*0.05, "lon": -3.3}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.Do(ctx, "link.chain_result", nil); err == nil {
		t.Error("a chain nobody asked about was answered")
	}
	if _, err := st.Do(ctx, "link.chain", map[string]any{"nodes": []any{"One", "Two", "Three"}}); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		r, err := st.Do(ctx, "link.chain_result", nil)
		if err != nil {
			t.Fatal(err)
		}
		if m = r.(map[string]any); m["busy"] != true {
			break
		}
	}
	hops, _ := m["hops"].([]map[string]any)
	if len(hops) != 2 || m["failed"] != "" {
		t.Fatalf("answered %v", m)
	}
	if hops[0]["to"] != "Two" || hops[1]["from"] != "Two" {
		t.Errorf("the hops do not meet: %v then %v", hops[0]["to"], hops[1]["from"])
	}
	if hops[1]["starts_km"] != hops[0]["km"] {
		t.Errorf("the second hop starts at %v and the first ends at %v", hops[1]["starts_km"], hops[0]["km"])
	}
	if hops[0]["cut"] == nil || hops[1]["directions"] == nil {
		t.Error("a hop says less than link.result does")
	}
	if w := m["weakest"].(map[string]any); w["from"] == "" {
		t.Error("the weakest hop does not say which direction it is")
	}
}

func TestAChainRefusesWhatIsNotOne(t *testing.T) {
	st, ctx, cancel := pairStore(t)
	defer cancel()
	for _, n := range []string{"One", "Two"} {
		if _, err := st.Do(ctx, "nodes.place", map[string]any{"name": n, "lat": 56.2, "lon": -3.3}); err != nil {
			t.Fatal(err)
		}
	}
	for want, names := range map[string][]any{
		"from 2 to":      {"One"},
		"follows itself": {"Two", "One", "One"},
		"Nobody":         {"One", "Nobody"},
	} {
		if _, err := st.Do(ctx, "link.chain", map[string]any{"nodes": names}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v answered %v, wanted %q", names, err, want)
		}
	}
}
