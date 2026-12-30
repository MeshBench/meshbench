// Package windowflags is the command line the MeshBench window takes.
//
// Two programs read it. The window itself is meshbench3, which is built with a
// toolkit the command line is not; `meshbench workbench` is how the clients and
// the command line open it. Declared once so the second can answer -h, refuse
// a flag that does not exist and list the networks on a machine with no
// display, and cannot come to describe a window that takes something else.
package windowflags

import (
	"flag"
	"fmt"
	"io"

	"github.com/MeshBench/meshbench/internal/app/fixture"
	"github.com/MeshBench/meshbench/internal/app/version"
)

// Options is what the window was asked for.
type Options struct {
	View          string
	Play          bool
	Fixture       string
	Seed          uint
	ControlSocket string

	listFixtures bool
	version      bool
}

// Register declares the flags on fs and returns where their values land.
func Register(fs *flag.FlagSet) *Options {
	o := &Options{}
	fs.StringVar(&o.View, "view", "", "open on guided, full, a Full area (build, run, explain, compare, connect, system) or breadboard; the view names MeshBench 2 used are taken too")
	fs.BoolVar(&o.Play, "play", false, "bring the firmware up and play once the network is open")
	fs.StringVar(&o.Fixture, "fixture", "fixture-fife-strict.json", "open this fixture or project at startup: a name (see -list-fixtures) or a path; empty for a blank network")
	fs.UintVar(&o.Seed, "seed", 0, "override the scenario's seed")
	fs.StringVar(&o.ControlSocket, "control-socket", "", "also answer scripts here: a unix socket path, or \"tcp\"; \"off\" for none")
	fs.BoolVar(&o.listFixtures, "list-fixtures", false, "list the built-in networks, and exit")
	fs.BoolVar(&o.version, "version", false, "print which build this is, and exit")
	return o
}

// Answered prints what was asked for where that needs no window, and says
// whether it did. A release is smoke-tested by asking on a machine that has no
// display, so this comes before anything touches one.
func (o *Options) Answered(w io.Writer) bool {
	switch {
	case o.version:
		_, _ = fmt.Fprintln(w, "MeshBench", version.Detail())
	case o.listFixtures:
		for _, n := range fixture.Embedded() {
			_, _ = fmt.Fprintln(w, n)
		}
	default:
		return false
	}
	return true
}
