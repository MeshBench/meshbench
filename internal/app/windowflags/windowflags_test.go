package windowflags

import (
	"flag"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/fixture"
)

func parsed(t *testing.T, args ...string) *Options {
	t.Helper()
	fs := flag.NewFlagSet("window", flag.ContinueOnError)
	o := Register(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatalf("%q: %v", args, err)
	}
	return o
}

// Every client's launch sends these three. A window that did not take one
// exits before it appears, which reads as MeshBench failing to start.
func TestTheWindowTakesWhatTheClientsSend(t *testing.T) {
	o := parsed(t, "-control-socket", "/tmp/a.sock", "-fixture", "fife-strict", "-seed", "42")
	if o.ControlSocket != "/tmp/a.sock" || o.Fixture != "fife-strict" || o.Seed != 42 {
		t.Errorf("read as %+v", o)
	}
	if o.Answered(&strings.Builder{}) {
		t.Error("a launch was answered without opening the window")
	}
}

func TestQuestionsAreAnsweredWithoutAWindow(t *testing.T) {
	var b strings.Builder
	if !parsed(t, "-list-fixtures").Answered(&b) || len(strings.Fields(b.String())) != len(fixture.Embedded()) {
		t.Errorf("-list-fixtures said %q", b.String())
	}
	b.Reset()
	if !parsed(t, "-version").Answered(&b) || !strings.HasPrefix(b.String(), "MeshBench ") {
		t.Errorf("-version said %q", b.String())
	}
}
