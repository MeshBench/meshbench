package main

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/pkg/client-go/meshbench"
)

// A classic panel that points at an item which has since been renamed would
// leave an old script opening nothing, so every target has to exist.
func TestClassicPanelsLandSomewhere(t *testing.T) {
	ids := map[string]bool{}
	for _, m := range modes {
		for _, g := range m.Groups {
			for _, it := range g.Items {
				ids[it.ID] = true
			}
		}
	}
	dock := map[string]bool{"Timeline": true, "Events": true, "Packet": true, "Log": true, "Nodes": true, "Scoreboard": true}
	for name, to := range classicPanels {
		switch {
		case to == "", to == "system:help", to == "system:licences":
		case strings.HasPrefix(to, "dock:"):
			if !dock[strings.TrimPrefix(to, "dock:")] {
				t.Errorf("%s goes to a Dock tab there is not: %s", name, to)
			}
		case !ids[to]:
			t.Errorf("%s goes to an item there is not: %s", name, to)
		}
	}
	for v, m := range classicViews {
		found := false
		for _, x := range modes {
			found = found || x.ID == m
		}
		if !found {
			t.Errorf("view %s goes to a mode there is not: %s", v, m)
		}
	}
}

// The clients name a node window's tabs from a list of their own, and a name
// this window does not know opens the wrong tab without saying so.
func TestEveryTabTheClientsOfferIsKnown(t *testing.T) {
	for _, tab := range meshbench.Tabs {
		if classicTabs[strings.ToLower(string(tab))] == "" {
			t.Errorf("the clients offer %q and this window does not say where it is", tab)
		}
	}
}
