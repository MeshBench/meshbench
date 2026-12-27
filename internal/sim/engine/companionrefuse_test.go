package engine

import (
	"strings"
	"testing"
)

// Somebody connecting a phone to a node that has not started is told what to
// press, not what an engine is missing.
func TestANodeThatIsNotRunningSaysWhatToPress(t *testing.T) {
	e := &Engine{nodes: []*Node{{}}}
	e.nodes[0].specRef().Name = "Ana"
	_, err := e.companionNode("Ana")
	if err == nil || !strings.Contains(err.Error(), "press Play") || strings.Contains(err.Error(), "engine:") {
		t.Errorf("a node that is not running answered %v", err)
	}
}
