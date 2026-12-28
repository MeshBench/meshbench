// Command meshbench3 is MeshBench's third interface: the same session as the
// workbench and headless mode, drawn in a web view by Wails.
//
// It is its own module so that the main build, and CI, need neither Wails nor
// WebKit. See README.md for how to build it.
package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"github.com/MeshBench/meshbench/internal/diag/console"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/packaging/icons"
	"log"
	"os"
	"os/signal"

	"github.com/MeshBench/meshbench/internal/app/session"
	_ "github.com/MeshBench/meshbench/internal/app/session/domains"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/app/version"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[string]("said")
	application.RegisterEvent[string]("failed")
	application.RegisterEvent[View]("view")
	application.RegisterEvent[View]("benchview")
	application.RegisterEvent[[]string]("confirmquit")
	application.RegisterEvent[ShellAsk]("shell")
}

// darkTitleBar is what Windows draws above the page, which has no light
// colours to match a light one.
var darkTitleBar = application.WindowsWindow{Theme: application.Dark}

func main() {
	// Windows starts a windowed program with nowhere to print, so -version said
	// nothing in a terminal and a crash from the Start menu left no trace.
	console.Adopt()
	console.RecordCrashes()
	view := flag.String("view", "", "open on guided, full, a Full area (build, run, explain, compare, connect, system) or breadboard; the old workbench's view names are taken too")
	play := flag.Bool("play", false, "bring the firmware up and play once the network is open")
	fixture := flag.String("fixture", "fixture-fife-strict.json", "open this fixture or project at startup; empty for a blank network")
	socket := flag.String("control-socket", "", "also answer scripts here: a unix socket path, or \"tcp\"; \"off\" for none")
	showVersion := flag.Bool("version", false, "print which build this is, and exit")
	flag.Parse()
	if *showVersion {
		// Before anything touches a display: a release is smoke-tested by
		// asking this on a machine that has none.
		fmt.Println(version.Detail())
		return
	}
	// First in whatever log is kept, so one sent to somebody says what it is of.
	fmt.Fprintln(os.Stderr, "MeshBench "+version.Detail())
	*fixture, *socket = fixtureFrom(*fixture), socketFrom(*socket)
	lockstepByDefault()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	boot := func() (*state.Store, *session.Sim) {
		//nolint:contextcheck // a warm's lifetime is the session's, not a request's
		return session.Boot(session.Options{})
	}
	b := NewField(ctx, boot, *socket)
	bb := NewBreadboard(ctx, b, boot)
	b.shell.bench = bb
	b.spare = bb.cur
	app := application.New(application.Options{
		Name:        "MeshBench",
		Description: "MeshBench 3",
		Icon:        icons.PNG,
		Services:    []application.Service{application.NewService(b), application.NewService(bb)},
		Assets:      application.AssetOptions{Handler: newMapTiles().withTiles(application.AssetFileServerFS(assets))},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	b.setApp(app)
	bb.setApp(app)
	b.start = Startup{View: *view, Play: *play}
	// Closing the window quits, unless that would lose something: then the
	// window asks first, and Quit(true) is the answer that closes it anyway.
	b.unsaved = func() []string { return unsavedOf(b) }
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "MeshBench 3 · " + version.Detail(),
		Width:            1480,
		Height:           920,
		MinWidth:         900,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(11, 10, 18),
		URL:              "/",
		Windows:          darkTitleBar,
		EnableFileDrop:   true,
	})
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		if files := e.Context().DroppedFiles(); len(files) > 0 {
			app.Event.Emit("filesdropped", files)
		}
	})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if b.quitting.Load() {
			return
		}
		if names := b.unsaved(); len(names) > 0 {
			e.Cancel()
			app.Event.Emit("confirmquit", names)
		}
	})

	b.settled = make(chan struct{})
	go func() {
		defer close(b.settled)
		// Behind the window rather than before it: a national fixture takes a
		// moment, and an application that has not appeared looks crashed.
		if *fixture != "" {
			if r := b.Open(*fixture); !r.OK {
				b.New()
				b.warn("Could not open " + *fixture + ": " + r.Said + " This is an empty network instead: File, then Open, has the others.")
			}
		} else {
			b.New()
		}
		if *play {
			b.Do("sim.play", nil)
		}
	}()
	go b.pump()
	go bb.pumpAs("benchview")
	if b.recovery = newRecovery(); b.recovery != nil {
		go b.recovery.keep(ctx, b, bb)
	}
	err := app.Run()
	b.recovery.close()
	// Every node is a process of ours; none may outlive the window.
	bb.Close()
	b.closeAll()
	if err != nil {
		log.Fatal(err)
	}
}

// lockstepByDefault holds emulated boards to the run's clock unless the
// environment already says otherwise. Running free, a board's firmware keeps
// the host's time while the frames reaching it keep the run's, so at any speed
// but one its timers and the traffic drift apart - and a day of replayed
// traffic measured for power is exactly what that spoils. Held, the run goes
// as fast as the boards manage, which the speed readout then says, and a board
// with nothing to do skips its idle time rather than waiting it out.
func lockstepByDefault() {
	if _, set := os.LookupEnv(emulated.EnvRenodeLockstep); !set {
		_ = os.Setenv(emulated.EnvRenodeLockstep, "1")
	}
}
