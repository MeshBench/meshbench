package session

import (
	"reflect"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

func TestRegionLinesAreUnsavedUntilSavedAndLostOnARestart(t *testing.T) {
	s := &Sim{}
	first, second := &firmware.Node{}, &firmware.Node{}
	s.noteTyped("R1", first, "region put east *")
	s.noteTyped("R1", first, "set flood.max 3") // saved as it is taken
	s.noteTyped("R1", first, "region allowf east")
	if u, l := s.unsavedFor("R1", first); !reflect.DeepEqual(u, []string{"region put east *", "region allowf east"}) || l != nil {
		t.Fatalf("unsaved %q lost %q", u, l)
	}
	// Restarted: the same lines are now lost.
	if u, l := s.unsavedFor("R1", second); u != nil || len(l) != 2 {
		t.Fatalf("after a restart: unsaved %q lost %q", u, l)
	}
	// Saved: nothing to say.
	s.noteTyped("R1", first, "region save")
	if u, l := s.unsavedFor("R1", first); u != nil || l != nil {
		t.Fatalf("after region save: unsaved %q lost %q", u, l)
	}
	if unsavedKind("region list") != "" || unsavedKind("REGION PUT x") != "keep" {
		t.Fatal("the wrong lines are counted")
	}
}
