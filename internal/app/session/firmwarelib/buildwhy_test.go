package firmwarelib

import (
	"errors"
	"strings"
	"testing"
)

// A branch that does not build said "exit status 3" over a list that put
// three board drivers, which never compile here, beside the one real error.
func TestAFailedBuildNamesTheErrorThatStoppedIt(t *testing.T) {
	lines := strings.Split("undefined reference to `mesh::Mesh::begin()'\n"+
		"Sources that did not compile, with the compiler's first error:\n"+
		"  examples/simple_repeater/UITask.cpp: examples/simple_repeater/UITask.cpp:16:39: error: expected initializer before 'PROGMEM'\n"+
		"  src/Mesh.cpp: src/Mesh.cpp:742:20: error: expected primary-expression before 'return'\n"+
		"  src/helpers/NRF52Board.cpp: src/helpers/NRF52Board.cpp:5:10: fatal error: bluefruit.h: No such file or directory", "\n")
	got := buildWhy(errors.New("exit status 3"), lines)
	if !strings.HasPrefix(got, "src/Mesh.cpp, line 742, does not compile: expected primary-expression before 'return'") {
		t.Errorf("said %q", got)
	}
	if got := buildWhy(errors.New("exit status 1"), []string{"no compiler"}); !strings.Contains(got, "exit status 1") {
		t.Errorf("with nothing to read it said %q", got)
	}
}
