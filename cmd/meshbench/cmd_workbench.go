package main

import (
	"context"
	"errors"
	"flag"
	"os"

	"github.com/MeshBench/meshbench/internal/app/windowflags"
)

// errNoWindow is said where this binary was built on its own.
var errNoWindow = errors.New("the MeshBench window, meshbench3, is not beside this program. " +
	"Every installed copy has it; from source, packaging/build-window.sh builds it. " +
	"`meshbench headless` runs the same session without it")

// runWorkbench opens the MeshBench window installed beside this binary, with
// the flags it was given.
//
// The window is a program of its own because it needs a web view to build and
// nothing else here does. The flags are read here first, so that a mistyped one
// and -h are answered in the terminal and on a machine with no display.
func runWorkbench(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("workbench", flag.ExitOnError)
	asked := windowflags.Register(fs)
	if err := parse(fs, args, "open the MeshBench window: build a network and run it"); err != nil {
		return err
	}
	if asked.Answered(os.Stdout) {
		return nil
	}
	window := windowBeside(os.Executable)
	if window == "" {
		return errNoWindow
	}
	return openWindow(ctx, window, args)
}
