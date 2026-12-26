package session

import (
	"net"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

func TestANativeNodeIsAttachedToWithTheDebuggerTheSystemHas(t *testing.T) {
	const path = "/Users/a person/fw/meshcore-simple_repeater"
	mac, mi, permit := nativeDebugger("darwin", 42, path)
	if mac != "lldb -p 42" || mi != "lldb" || !strings.Contains(permit, "Xcode") {
		t.Errorf("a Mac was handed %q (%s): %s", mac, mi, permit)
	}
	linux, mi, permit := nativeDebugger("linux", 42, path)
	if linux != `gdb -p 42 "`+path+`"` || mi != "gdb" || !strings.Contains(permit, "ptrace") {
		t.Errorf("Linux was handed %q (%s): %s", linux, mi, permit)
	}
	if _, _, permit := nativeDebugger("windows", 42, path); strings.Contains(permit, "ptrace") {
		t.Errorf("Windows was told about ptrace: %s", permit)
	}
}

// A panel asks whether a node is being debugged each time it opens. Asking
// used to be the same as turning it on, which restarted the board.
func TestAskingWhetherANodeIsDebuggedDoesNotTurnItOn(t *testing.T) {
	s := &Sim{eng: engine.New(nil, engine.Config{StepMs: 10})}
	board := &emulated.EmulatedNode{}
	if got := s.debugging("T-Deck", board); got["debugging"] != false || len(got) != 2 {
		t.Errorf("a node nobody debugs answered %v", got)
	}
	if _, on := s.eng.Debugging("T-Deck"); on {
		t.Error("asking turned debugging on")
	}
	s.eng.SetDebug("T-Deck", &engine.Debug{GDBPort: 3333})
	got := s.debugging("T-Deck", board)
	if got["debugging"] != true || got["attach"] == nil || got["native_debug"] == nil {
		t.Errorf("a debugged board answered %v", got)
	}
}

func TestADebuggerIsGivenAnotherPortWhen3333IsTaken(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:3333")
	if err == nil {
		defer func() { _ = l.Close() }()
	}
	port, err := debugPort()
	if err != nil || port == 3333 || port == 0 {
		t.Errorf("with 3333 taken it chose %d, %v", port, err)
	}
}
