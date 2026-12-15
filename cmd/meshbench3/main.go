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
	"log"
	"os"
	"os/signal"

	"github.com/MeshBench/meshbench/internal/app/session"
	_ "github.com/MeshBench/meshbench/internal/app/session/domains"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/app/version"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[string]("said")
	application.RegisterEvent[View]("view")
	application.RegisterEvent[View]("benchview")
}

func main() {
	fixture := flag.String("fixture", "fixture-fife-strict.json", "open this fixture or project at startup; empty for a blank network")
	socket := flag.String("control-socket", "", "also answer scripts here: a unix socket path, or \"tcp\"; \"off\" for none")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	//nolint:contextcheck // a warm's lifetime is the session's, not a request's
	st, sm := session.Boot(session.Options{})
	go st.Run(ctx)

	if *socket != "off" {
		if srv, err := session.ServeControlAt(ctx, st, *socket); err != nil {
			// A window with no socket is still usable; say so and go on.
			fmt.Fprintln(os.Stderr, "control socket:", err)
		} else {
			defer func() { _ = srv.Close() }()
		}
	}

	b := NewBridge(ctx, st, sm)
	bb := NewBreadboard(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{})
	})
	app := application.New(application.Options{
		Name:        "MeshBench",
		Description: "MeshBench 3",
		Services:    []application.Service{application.NewService(b), application.NewService(bb)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	b.setApp(app)
	bb.setApp(app)
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "MeshBench 3 · " + version.Detail(),
		Width:            1480,
		Height:           920,
		MinWidth:         900,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(11, 10, 18),
		URL:              "/",
	})

	go func() {
		// Behind the window rather than before it: a national fixture takes a
		// moment, and an application that has not appeared looks crashed.
		if *fixture != "" {
			if _, err := st.Do(ctx, "project.open", *fixture); err != nil {
				app.Event.Emit("said", "Could not open "+*fixture+": "+err.Error())
				_, _ = st.Do(ctx, "project.new", nil)
			}
		} else {
			_, _ = st.Do(ctx, "project.new", nil)
		}
	}()
	go b.pump()
	err := app.Run()
	// Every node is a process of ours; none may outlive the window.
	bb.Close()
	sm.Close()
	st.Close()
	if err != nil {
		log.Fatal(err)
	}
}
