package main

import "testing"

func TestStripValueReachesTypedAnswers(t *testing.T) {
	type reading struct {
		ID    string  `json:"id"`
		Value float64 `json:"value"`
	}
	got := stripValue(map[string]any{"node": "Board-Relay", "channels": []reading{{ID: "Board-Relay|sent", Value: 3}}})
	ch := got.(map[string]any)["channels"].([]any)[0].(map[string]any)
	if got.(map[string]any)["node"] != "Relay" || ch["id"] != "Relay|sent" || ch["value"] != 3.0 {
		t.Fatalf("stripValue = %v", got)
	}
}

// A file the session wrote keeps its real path: the node's directory carries
// the prefixed name, and stripping it pointed the page at a file that is not
// there, so a board's screen never showed on a breadboard.
func TestStripValueLeavesFilePathsAlone(t *testing.T) {
	p := "/home/x/.local/share/meshbench/nodes/Board-T-Deck/screen.png"
	got := stripValue(map[string]any{"node": "Board-T-Deck", "path": p}).(map[string]any)
	if got["path"] != p || got["node"] != "T-Deck" {
		t.Fatalf("stripValue = %v", got)
	}
}

// A script asks through breadboard.do, and is told the same real path the
// window is.
func TestAScriptIsToldWhereTheFileIs(t *testing.T) {
	p := "/home/x/.cache/meshbench/nodefs/Board-Hill/screen.png"
	r := Result{OK: true, Value: stripValue(map[string]any{"node": "Board-Hill", "path": p})}
	got := answered(r).(map[string]any)["value"].(map[string]any)
	if got["path"] != p || got["node"] != "Hill" {
		t.Fatalf("answered %v", got)
	}
}
