package session

import (
	"slices"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A preset changed the model and never reached the firmware, which stayed on
// the settings it was built with.
func TestANodeIsToldTheNetworksRadioSettings(t *testing.T) {
	p, _ := scenario.PresetByLabel("USA/Canada (Recommended)")
	n := scenario.Node{Name: "r", Kind: scenario.SimpleRepeater, Radio: p.Config()}
	prov := DefaultProvisioning()
	at := time.Unix(scenarioEpoch, 0)

	got := prov.CommandsFor(n, at)
	for _, want := range []string{"set radio 910.525,62.5,7,5", "tempradio 910.525,62.5,7,5,1440"} {
		if !slices.Contains(got, want) {
			t.Errorf("%q was not sent: %q", want, got)
		}
	}
	prov.SetRadio = false
	if off := prov.CommandsFor(n, at); len(off) != len(got)-2 {
		t.Errorf("switched off, it still sends %q", off)
	}
	n.Kind = scenario.Companion
	prov.SetRadio = true
	if c := prov.CommandsFor(n, at); len(c) != len(got)-2 {
		t.Errorf("a companion has no console, and was sent %q", c)
	}
}
