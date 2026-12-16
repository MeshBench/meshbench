package session

import "testing"

// A checkpoint is picked by what it was called and when it was taken, not by
// the filename its name was sanitised into, so the list says both.
func TestCheckpointsListWhatEachOneIs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("APPDATA", home)
	store, ctx := openedFixture(t)
	if _, err := store.Do(ctx, "session.checkpoint", map[string]any{"name": "Before moving Markinch!"}); err != nil {
		t.Fatal(err)
	}
	reply, err := store.Do(ctx, "session.checkpoints", nil)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := reply.(map[string]any)["details"].([]map[string]any)
	if len(rows) != 1 {
		t.Fatalf("details: %v", reply)
	}
	r := rows[0]
	if r["name"] != "Before moving Markinch!" || r["file"] == r["name"] || r["nodes"].(int) == 0 {
		t.Fatalf("row: %v", r)
	}
}
