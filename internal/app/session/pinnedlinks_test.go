package session

import (
	"testing"
)

// The Link panel pins the pair it shows: the pin lands in the world, so a
// save writes it, and unpinning takes it out again.
func TestAPinnedLinkIsTheNetworksUntilUnpinned(t *testing.T) {
	st, ctx, _ := openedFife(t)
	nodes := st.Snapshot().Nodes
	if len(nodes) < 2 {
		t.Skip("the fixture has fewer than two nodes")
	}
	a, b := nodes[0].Name, nodes[1].Name
	do(t, st, ctx, "link.pin", map[string]any{"a": a, "b": b, "loss_db": 141.5, "note": "measured"})
	pins := st.Snapshot().PinnedLinks
	if len(pins) != 1 || pins[0].LossDB != 141.5 || pins[0].Note != "measured" {
		t.Fatalf("after link.pin the world holds %+v", pins)
	}
	// Pinning the pair again, either way round, replaces the figure rather
	// than adding a second pin the loader would refuse.
	do(t, st, ctx, "link.pin", map[string]any{"a": b, "b": a, "loss_db": 150})
	if pins := st.Snapshot().PinnedLinks; len(pins) != 1 || pins[0].LossDB != 150 {
		t.Fatalf("re-pinning left %+v", pins)
	}
	do(t, st, ctx, "link.unpin", map[string]any{"a": a, "b": b})
	if pins := st.Snapshot().PinnedLinks; len(pins) != 0 {
		t.Fatalf("after link.unpin the world still holds %+v", pins)
	}
}

// A pin the network cannot honour is refused, not stored.
func TestAPinTheNetworkCannotHonourIsRefused(t *testing.T) {
	st, ctx, node := openedFife(t)
	for _, p := range []map[string]any{
		{"a": node, "b": "no such node", "loss_db": 140.0},
		{"a": node, "b": node, "loss_db": 140.0},
		{"a": node, "b": st.Snapshot().Nodes[1].Name, "loss_db": -3.0},
		{"a": node, "b": st.Snapshot().Nodes[1].Name},
	} {
		if _, err := st.Do(ctx, "link.pin", p); err == nil {
			t.Errorf("link.pin %v was accepted", p)
		}
	}
	if _, err := st.Do(ctx, "link.unpin", map[string]any{"a": node, "b": st.Snapshot().Nodes[1].Name}); err == nil {
		t.Error("unpinning a pair that is not pinned was accepted")
	}
	if pins := st.Snapshot().PinnedLinks; len(pins) != 0 {
		t.Fatalf("refused pins were stored: %+v", pins)
	}
}
