package session

import (
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func told(s *Sim, n scenario.Node) string {
	var out []string
	for _, l := range s.provisionLines(n, time.Unix(scenarioEpoch, 0)) {
		out = append(out, l.Command)
	}
	return strings.Join(out, "\n")
}

// Both switches were kept and read back and sent to nobody: a study set to
// scope itself by its area ran unscoped, with nothing to say so.
func TestTheStudyAreasRegionReachesTheNodes(t *testing.T) {
	s := &Sim{areas: []scenario.Boundary{{Name: "Perth and Kinross"}}}
	n := scenario.Node{Name: "A", Kind: scenario.SimpleRepeater, Regions: []string{"#sco"}}
	if got := told(s, n); strings.Contains(got, "perth") {
		t.Fatalf("a region nobody asked for:\n%s", got)
	}
	s.provisioning().RegionFromArea = true
	got := told(s, n)
	for _, want := range []string{"region put sco", "region put perth-and-kinross", "region allowf perth-and-kinross"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "region default") {
		t.Errorf("a scope nobody asked for:\n%s", got)
	}
	s.provisioning().DefaultScope = true
	if got := told(s, n); !strings.Contains(got, "region default perth-and-kinross") {
		t.Errorf("the default scope was not sent:\n%s", got)
	}
	if len(n.Regions) != 1 {
		t.Errorf("the scenario's own node was changed: %v", n.Regions)
	}
}

func TestARegionANodeAlreadyHoldsIsNotSentTwice(t *testing.T) {
	s := &Sim{areas: []scenario.Boundary{{Name: "Fife"}}}
	s.provisioning().RegionFromArea = true
	got := told(s, scenario.Node{Name: "A", Kind: scenario.SimpleRepeater, Regions: []string{"#fife"}})
	if c := strings.Count(got, "region put fife"); c != 1 {
		t.Errorf("sent %d times:\n%s", c, got)
	}
}
