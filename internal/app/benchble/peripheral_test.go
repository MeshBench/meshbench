package benchble

import (
	"strings"
	"testing"
)

// The name a phone sees is the computer's own on Windows, which tells nobody
// which node to stop.
func TestASecondNodeIsToldWhichOneHasTheBluetooth(t *testing.T) {
	mu.Lock()
	current = &Peripheral{Node: "Ana", Local: "A-COMPUTER"}
	mu.Unlock()
	t.Cleanup(func() { mu.Lock(); current = nil; mu.Unlock() })
	_, err := Serve("Bo", "MSIM-Bo", "127.0.0.1:1")
	if err == nil || !strings.Contains(err.Error(), "stop serving Ana first") {
		t.Errorf("the refusal does not name the node: %v", err)
	}
}
