package nodeantenna_test

import "testing"

func TestAPlaceCanBeNoisy(t *testing.T) {
	st, ctx := newSim(t)
	was := got(t, st, ctx, "node.noise", "Mast")
	quiet, ok := was["quiet_dbm"].(float64)
	if !ok || was["floor_dbm"] != quiet {
		t.Fatalf("a node starts somewhere quiet: %v", was)
	}
	got(t, st, ctx, "node.noise", map[string]any{"node": "Mast", "floor_dbm": -98})
	if a := got(t, st, ctx, "node.noise", "Mast"); a["floor_dbm"] != -98.0 || a["quiet_dbm"] != quiet {
		t.Errorf("after setting it: %v", a)
	}
	got(t, st, ctx, "node.noise", map[string]any{"node": "Mast", "floor_dbm": quiet})
	if a := got(t, st, ctx, "node.noise", "Mast"); a["floor_dbm"] != quiet {
		t.Errorf("put back: %v", a)
	}
	if _, err := st.Do(ctx, "node.noise", map[string]any{"node": "Mast", "floor_dbm": -190}); err == nil {
		t.Error("a floor below the receiver's own was taken")
	}
}
