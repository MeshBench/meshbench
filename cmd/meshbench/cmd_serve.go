package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/MeshBench/meshbench/internal/app/fixture"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// runServe gives an application developer a mesh and an address, and nothing
// else to think about.
//
//	meshbench serve
//
// It loads a network, starts real MeshCore firmware on every node, and exposes
// one companion over TCP or a virtual serial port. Point your client at what it
// prints. No project to configure, no scenario to build, no code to change.
//
// Simulated time keeps pace with the wall clock, because the client's own
// timeouts do: an app that waits five seconds for a reply has to be waiting
// five simulated seconds, or every timing it measures is a property of how
// fast this machine steps the engine. The fixture's sends play as they do
// under test, so the mesh is as busy as the fixture says it is.
func runServe(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	store := terrainFlags(fs)
	path := fs.String("fixture", "", "network to run; the smallest shipped one by default")
	node := fs.String("node", "", "which companion to expose; the first one by default")
	serial := fs.Bool("serial", false, "expose a virtual serial device instead of TCP")
	addr := fs.String("addr", "127.0.0.1:0", "address to listen on; port 0 picks a free one")
	quiet := fs.Bool("quiet", false, "print the endpoint and nothing else")
	speed := fs.Float64("speed", 1, "simulated seconds per wall-clock second; 0 runs as fast as the engine can, "+
		"which a client with timeouts will misread")
	if err := parse(fs, args, "run a mesh and expose a companion to your app"); err != nil {
		return err
	}

	p := *path
	if p == "" {
		var err error
		if p, err = defaultFixture(); err != nil {
			return err
		}
	}
	fx, err := fixture.Load(p)
	if err != nil {
		return err
	}
	t, err := store()
	if err != nil {
		return err
	}

	sf, bw, freq := radioOf(fx)
	e := engine.New(t, engine.Config{
		FreqMHz: freq, SF: sf, BandwidthHz: bw, CodingRate: 1,
		NoiseFigDB: 6, StepMs: 10, Seed: fx.Seed,
		PinnedLinks: fx.Links, ExcessPathLossDB: excessOf(fx),
	})
	defer func() { _ = e.Close() }()
	for _, n := range fx.Nodes {
		e.Add(n, nil)
	}
	if !*quiet {
		fmt.Printf("%s: %d nodes, starting firmware\n", fx.Name, len(fx.Nodes))
	}
	if err := e.AttachNative(ctx, fx.Seed); err != nil {
		return err
	}
	if err := provision(ctx, e, fx, true); err != nil {
		return err
	}

	target := *node
	if target == "" {
		for _, n := range fx.Nodes {
			if n.Kind.Application() == "companion_radio" {
				target = n.Name
				break
			}
		}
	}
	if target == "" {
		return fmt.Errorf("%s has no companion to expose", fx.Name)
	}
	if *speed < 0 {
		return fmt.Errorf("-speed %.2f: time does not run backwards", *speed)
	}
	// The served node belongs to the client, like a USB cable: a schedule
	// typing into it as well would interleave two writers on one port.
	for _, snd := range fx.Sends {
		if snd.Node == target {
			return fmt.Errorf("%s schedules sends at %s, the companion being served; "+
				"serve another with -node, or move those sends", fx.Name, target)
		}
	}
	sch := newSchedule(fx.Sends, *quiet)

	var link *engine.CompanionLink
	if *serial {
		link, err = e.ServeCompanionSerial(target)
	} else {
		link, err = e.ServeCompanionTCP(target, *addr)
	}
	if err != nil {
		return err
	}

	if *quiet {
		fmt.Println(link.Addr)
	} else {
		fmt.Printf("\n  %s  %s\n  node %s, %d nodes running real MeshCore firmware\n\n"+
			"  Point your client at that. Ctrl-C to stop.\n\n",
			link.Kind, link.Addr, link.Node, e.FirmwareCount())
	}

	// The mesh has to keep running for the client to have anything to talk to,
	// so time advances until interrupted. Everything the client sends crosses a
	// simulated radio to real firmware on every other node.
	//
	// Paced in short steps: a client's write lands between steps, so a step as
	// long as a second would hold its frame for up to a second of simulated
	// time before the firmware saw it.
	pace := newPacer(*speed, e.NowMs())
	lastReport := e.NowMs()
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		now := e.NowMs()
		if err := sch.fire(running{e}, now); err != nil {
			return err
		}
		if err := e.Run(ctx, sch.nextDue(now, now+pace.stepMs())); err != nil {
			return err
		}
		pace.wait(e.NowMs())
		if !*quiet && e.NowMs()-lastReport >= 30000 {
			lastReport = e.NowMs()
			fmt.Printf("  %.0f s simulated, client %s\n", float64(e.NowMs())/1000,
				map[bool]string{true: "attached", false: "not attached yet"}[link.Attached()])
		}
	}
}

// pacer holds simulated time to a multiple of the wall clock.
type pacer struct {
	speed   float64
	wall0   time.Time
	sim0    uint32
	sleepFn func(time.Duration)
	nowFn   func() time.Time
}

func newPacer(speed float64, simNow uint32) *pacer {
	return &pacer{speed: speed, wall0: time.Now(), sim0: simNow, sleepFn: time.Sleep, nowFn: time.Now}
}

// stepMs is how far to run before checking the clock again: twenty
// milliseconds of wall time, so a client's frame waits no longer than that.
func (p *pacer) stepMs() uint32 {
	if p.speed <= 0 {
		return 1000
	}
	return uint32(max(10, 20*p.speed))
}

// wait sleeps until the wall clock has caught up with simulated time. When
// the engine is the slow one it does not make the lag up afterwards: running
// flat out to repay it would hand the client a burst of simulated time, which
// its timeouts read as a mesh gone silent. The lag is absorbed instead, and
// pacing carries on from here.
func (p *pacer) wait(simNow uint32) {
	if p.speed <= 0 {
		p.sleepFn(time.Millisecond)
		return
	}
	now := p.nowFn()
	due := p.wall0.Add(time.Duration(float64(simNow-p.sim0) / p.speed * float64(time.Millisecond)))
	if d := due.Sub(now); d > 0 {
		p.sleepFn(d)
		return
	}
	p.wall0, p.sim0 = now, simNow
}

// defaultFixture finds a shipped network without the caller naming one.
func defaultFixture() (string, error) {
	var roots []string
	if self, err := os.Executable(); err == nil {
		roots = append(roots, filepath.Join(filepath.Dir(self), "fixtures"))
	}
	roots = append(roots, "fixtures")
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, ".cache", "meshbench", "fixtures"))
	}
	for _, r := range roots {
		p := filepath.Join(r, "fixture-fife-strict.json")
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no shipped network found; pass one with -fixture")
}
