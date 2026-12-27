package engine

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Somebody connecting a phone to a node that has not started is told what to
// press, not what an engine is missing.
func TestANodeThatIsNotRunningSaysWhatToPress(t *testing.T) {
	n := &Node{}
	n.state.Store(&nodeState{spec: scenario.Node{Name: "Ana"}})
	e := &Engine{nodes: []*Node{n}}
	_, err := e.companionNode("Ana")
	if err == nil || !strings.Contains(err.Error(), "press Play") || strings.Contains(err.Error(), "engine:") {
		t.Errorf("a node that is not running answered %v", err)
	}
}
