package session

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

type crashed struct{}

func (crashed) Crash() (firmware.Crash, string) {
	return firmware.Crash{Count: 3, Last: "Guru Meditation Error"}, ""
}

// A crash nobody knows a fix for only pointed at the console. The build that
// worked is the one before it.
func TestACrashedNodeCanGoBackToTheBuildBefore(t *testing.T) {
	st, ctx := bulkSession(t, "a")
	s := &Sim{}
	if _, err := st.Do(ctx, "node.previous_firmware", "a"); err == nil || !strings.Contains(err.Error(), "only had the one build") {
		t.Errorf("a node with one build: %v", err)
	}
	s.nodes = []scenario.Node{{Name: "a"}}
	if c := s.crashOf("a", crashed{}); c.Before != "" {
		t.Errorf("a build before the first: %q", c.Before)
	}
	for _, v := range []string{"v1.17.1", "v1.19.0"} {
		if err := s.setFirmware("a", Build{Version: v, Board: "Heltec_v3", Role: "simple_repeater"}); err != nil {
			t.Fatal(err)
		}
	}
	if c := s.crashOf("a", crashed{}); c == nil || c.Before != "v1.17.1 for Heltec_v3" {
		t.Errorf("the crash names %+v", c)
	}
}
