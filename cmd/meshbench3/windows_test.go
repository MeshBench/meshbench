package main

import "testing"

// Close the extra windows must close every window opened beside the main
// one and never the main one, which has no name.
func TestOnlyTheSideWindowsAreClosedByDockAll(t *testing.T) {
	for name, want := range map[string]bool{
		"node:West Lomond": true, "output:West Lomond": true, "item:compare/exp": true,
		"": false, "main": false, "nodes": false,
	} {
		if isSolo(name) != want {
			t.Errorf("isSolo(%q) = %v", name, !want)
		}
	}
}

// A panel's window is addressed by its mode and item, so a classic script
// naming the panel has to find both.
func TestAPanelNamedByAClassicScriptFindsItsMode(t *testing.T) {
	to, ok := where("results")
	if !ok {
		t.Fatal("results is not a panel")
	}
	m, it, ok := itemOf(to)
	if !ok || m != "compare" || it.ID != "exp" {
		t.Errorf("results is %q in %q", it.ID, m)
	}
}
