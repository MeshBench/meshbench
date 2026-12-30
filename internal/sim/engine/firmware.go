package engine

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
	"github.com/MeshBench/meshbench/internal/firmware/native"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// AttachNative starts a real MeshCore build for every node that runs firmware.
//
// This is what separates the project from a packet-level simulator, and until
// something calls it the engine is only exercising its own channel. A node with
// firmware relays because MeshCore decided to, on an SNR that came out of a
// demodulator; a node without it relays because a test injected something.
//
// Nodes that do not run firmware — SDR observers, and custom emitters that are
// only present to interfere — are skipped rather than given one.
func (e *Engine) AttachNative(ctx context.Context, seed uint64) error {
	return e.AttachNativeProgress(ctx, seed, nil)
}

// AttachNativeProgress is AttachNative with a progress callback and bounded
// concurrency. The callback is serialised, so it may write to variables the
// caller reads after this returns without a lock of its own.
//
// Both exist for the same reason: a Scotland-sized scenario is 155 nodes, and
// starting them one at a time is minutes of work with nothing said about it.
// Driven from the control socket, which runs on the frame thread, that is a
// window frozen for the duration - indistinguishable from a crash, and reported
// as one.
//
// progress is called from the calling goroutine's perspective at each
// completion, with the count done and the total to do. It may be nil.
func (e *Engine) AttachNativeProgress(ctx context.Context, seed uint64, progress func(done, total int)) error {
	return e.attach(ctx, seed, progress, "")
}

func (e *Engine) attach(ctx context.Context, seed uint64, progress func(done, total int), only string) error {
	// One whole-mesh attach at a time. The second caller waits here, and by
	// the time it runs the first has set Firmware on every node it started, so
	// the filter below finds them running and leaves them alone rather than
	// booting a second emulator onto the same node's storage.
	e.attachMu.Lock()
	defer e.attachMu.Unlock()

	// The network may have been replaced or shut down while this attach waited
	// its turn. Starting a hundred processes for it now would start a hundred
	// nothing will ever tick, close, or count.
	if e.isClosed() {
		return ErrClosedDuringAttach
	}
	waits, stop := e.untilClosed(ctx)
	defer stop()

	e.mu.Lock()
	nodes := make([]*Node, len(e.nodes))
	copy(nodes, e.nodes)
	// A node held down - stopped, or out of power - stays down: starting
	// "every node" is not a reason for a flat battery to come back.
	down := maps.Clone(e.keptDown)
	e.mu.Unlock()
	idle := func(n *Node) bool {
		return n.specRef().Kind.RunsFirmware() && n.Firmware == nil && !down[n.specRef().Name] &&
			(only == "" || n.specRef().Name == only)
	}

	// Resolving is per distinct build and hits the network on a cache miss, so
	// it happens once, up front, rather than racing inside the workers.
	resolved := map[string]string{}
	var resolveErr error
	todo := 0
	for _, n := range nodes {
		if !idle(n) {
			continue
		}
		todo++
		// An emulated node's firmware is a published board image, already in
		// the cache. Resolving a native build for it would fail on a version
		// that was never built for this machine, and take the whole attach down
		// with it.
		if n.specRef().Firmware.Emulated() {
			continue
		}
		role := n.specRef().Application()
		key := string(role) + "@" + n.specRef().Firmware.Version
		if _, ok := resolved[key]; ok {
			continue
		}
		path, err := firmware.Resolve(ctx, "", string(role), n.specRef().Firmware.Version,
			firmware.DefaultCacheDir())
		if err != nil {
			if resolveErr == nil {
				resolveErr = fmt.Errorf("%s: %w", n.specRef().Name, err)
			}
			continue
		}
		resolved[key] = path
	}
	e.mu.Lock()
	e.builds = e.builds[:0]
	for key, path := range resolved {
		e.builds = append(e.builds, Build{Key: key, Path: path, Sum: shortSum(path)})
	}
	sort.Slice(e.builds, func(i, j int) bool { return e.builds[i].Key < e.builds[j].Key })
	e.mu.Unlock()

	// Bounded concurrency: the work is process startup and a socket handshake,
	// so it is latency, not CPU, and running it one at a time wastes all of it.
	// Bounded rather than unbounded because each one is a real process.
	workers := runtime.NumCPU()
	if workers > 12 {
		workers = 12
	}
	if workers < 1 {
		workers = 1
	}

	var mu sync.Mutex
	// Progress callbacks are serialised on their own lock, not on mu.
	// Every worker reports, so an unguarded callback runs concurrently
	// with itself and races whatever the caller's closure writes - which
	// is a bug in every caller rather than in one of them, so it is fixed
	// here. Its own lock, because holding mu across somebody else's code
	// invites a deadlock the callers cannot see.
	var pmu sync.Mutex
	attached, failed, done := 0, 0, 0
	var firstErr = resolveErr

	type job struct {
		i int
		n *Node
	}
	jobs := make(chan job)
	var wg sync.WaitGroup

	fail := func(err error) {
		mu.Lock()
		failed++
		if firstErr == nil {
			firstErr = err
		}
		mu.Unlock()
	}

	// work attaches one node. The caller has already filtered to nodes that
	// need firmware, so there is nothing to skip here.
	work := func(i int, n *Node) {
		// The node as it was when its start began. A boot takes seconds, and a
		// change made during it is for the next start, not a description of
		// this one.
		spec := n.Spec()
		// Checked again here, and once more when the node is handed over: an
		// attach of a national fixture is minutes of work, and the engine can
		// go away at any point during it.
		if e.isClosed() {
			fail(fmt.Errorf("%s: %w", spec.Name, ErrClosedDuringAttach))
			return
		}
		// A seed per node, derived from the run's seed and the node's index.
		// Sharing one seed would give every node the same identity, and a mesh
		// where every repeater has the same public key does not behave like a
		// mesh at all.
		// Which application this node runs. Not a property of the engine and
		// not a switch on a node type: the scenario says which firmware is
		// loaded, and that is the whole of what makes a node a repeater rather
		// than a companion.
		role := spec.Application()
		// One resolve per distinct build, not per node. Six hundred repeaters
		// share one binary; resolving each separately made six hundred GitHub
		// API calls, and the unauthenticated rate limit turned node 61 onward
		// into "403 Forbidden" — which read as missing firmware.
		// Which backend runs this node is the node's own business: a board
		// means published hardware firmware under an emulator, and no board
		// means a build for this machine. Not a switch on node type, and not a
		// global mode - a scenario mixing the two is the point of having both.
		var backend firmware.Backend
		var stderr io.Writer
		if spec.Firmware.Emulated() {
			//nolint:contextcheck // the board's sockets last as long as the board, not the start
			em, err := emulatedBackend(spec, e.Config.UnverifiedWiring, e.Config.Seed)
			if err != nil {
				fail(fmt.Errorf("%s: %w", spec.Name, err))
				return
			}
			if d, ok := e.Debugging(spec.Name); ok {
				em.GDBPort, em.GDBWait = d.GDBPort, d.Wait
			}
			em.Bootloader = e.takeBootloader(spec.Name)
			backend = em
		} else {
			key := string(role) + "@" + spec.Firmware.Version
			path, ok := resolved[key]
			if !ok {
				// Its build did not resolve above. One node's missing build
				// must not abandon the other two hundred.
				fail(fmt.Errorf("%s: no build for %s", spec.Name, key))
				return
			}
			// The firmware's own diagnostics are the only window into a native
			// node, and discarding them meant a node that stopped ticking left
			// nothing behind to say why. An emulated node keeps console.log
			// beside it for the same reason; this is the native equivalent.
			dir := firmware.NodeWorkDir(spec.Name)
			if err := os.MkdirAll(dir, 0o755); err == nil {
				if f, err := os.Create(filepath.Join(dir, "stderr.log")); err == nil {
					stderr = f
				}
			}
			backend = e.nativeBackend(&spec, path, dir, stderr, seed)
		}
		fw, err := firmware.Start(ctx, spec.Name, backend)
		if err != nil {
			firmware.CloseLog(stderr)
			fail(fmt.Errorf("start %s: %w", spec.Name, err))
			return
		}
		// Start returns once the process exists, not once it has connected. The
		// engine ticks immediately afterwards, and a tick to a bridge with
		// nothing on the other end fails — so the wait is not a convenience,
		// it is the difference between working and not.
		if err := waitAttached(waits, fw, attachBudget(workers)); err != nil {
			_ = fw.Close()
			fail(fmt.Errorf("%s: %w", spec.Name, e.whyNotStarted(err)))
			return
		}

		// A boot offset per node, so they do not all start their timers at the
		// same instant.
		//
		// Real repeaters are powered on weeks apart; every one of these starts
		// at t=0 with an identical timer phase, so their adverts fire on the
		// same millisecond for ever — a permanent, self-inflicted collision
		// that exists in no real network. Derived from the run seed, so it is
		// stagger rather than noise: the same scenario still replays exactly.
		//
		// Up to the advert interval itself (the repeater default is 2 minutes),
		// because a stagger smaller than the period being staggered only moves
		// the pile-up.
		off := uint32(0)
		if e.StaggerBoot && only == "" {
			off = bootOffsetMs(seed, i, e.BootSpreadMs)
		}
		// Bounded, like the attach before it. This wait is why a Scotland-sized
		// run froze the application outright: the node's process had gone, so
		// the ack it waits for could never arrive, and the background context
		// gave it no deadline to give up at.
		//
		// Scaled by how much simulated time is being asked for, not fixed. The
		// boot offset can be a couple of minutes, and since the radio became
		// real - MeshCore's driver over RadioLib over a virtual chip - each
		// simulated millisecond costs far more CPU than the old stub did. A
		// timeout sized for that stub failed every node in a 154-node scenario
		// on a stagger it had happily handled the week before.
		advCtx, cancel := context.WithTimeout(waits, bootAdvanceTimeout(off))
		// Told how loud its channel is first: a firmware measures its noise
		// floor as it starts, and MeshCore's then refuses much louder readings.
		if err = fw.Bridge.SetChannel(false, e.quietLevel(i)); err == nil {
			err = fw.Bridge.Advance(advCtx, off)
		}
		cancel()
		if err != nil {
			_ = fw.Close()
			fail(fmt.Errorf("%s: boot offset: %w", spec.Name, e.whyNotStarted(err)))
			return
		}

		if !e.adopt(i, fw, off, spec.Firmware) {
			// The engine closed while this node was starting, so nothing is
			// left that would ever tick it or shut it down. Stopped here or it
			// is a MeshCore process with no owner, running until the whole
			// application exits.
			_ = fw.Close()
			fail(fmt.Errorf("%s: %w", spec.Name, ErrClosedDuringAttach))
			return
		}
		mu.Lock()
		attached++
		mu.Unlock()
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				work(j.i, j.n)
				mu.Lock()
				done++
				d := done
				mu.Unlock()
				if progress != nil {
					pmu.Lock()
					progress(d, todo)
					pmu.Unlock()
				}
			}
		}()
	}
	for i, n := range nodes {
		if !idle(n) {
			continue
		}
		jobs <- job{i, n}
	}
	close(jobs)
	wg.Wait()
	if failed > 0 {
		// A partial mesh is a different network, not a slightly worse one, so
		// the caller hears exactly how partial. The nodes that did start stay
		// up: a fix (a downloaded build, a freed rate limit) can attach the
		// rest without restarting these.
		return startFailure{up: attached, down: failed, first: firstErr}
	}
	return nil
}

// nativeBackend is a node's build for this machine, started on the node's own
// radio: the one its transmissions are timed by. The run's was passed here
// while phyOf timed the air by the node's, so a node set apart from the run's
// settings estimated its airtime for one modulation while the engine held the
// channel for another, and gave up on each send before the engine said it had
// finished.
func (e *Engine) nativeBackend(n *scenario.Node, path, dir string, stderr io.Writer, seed uint64) firmware.Backend {
	radio := e.phyOf(n)
	linux := linuxLaunch(n, path)
	// A build for a Linux board, on a computer that cannot run it directly,
	// goes to the bench's Linux VM; everything else about it is the same.
	if linux != nil && linuxvm.Wanted() {
		return &linuxvm.Node{
			Name: n.Name, Path: path, Launch: *linux, Log: stderr,
			Radio: firmware.LinuxRadio{FreqMHz: radio.freqMHz, BandwidthKHz: radio.bandwidthHz / 1000,
				SF: radio.sf, CodingRate: radio.codingRate},
			Seed: uint32(nativeIdentitySeed(seed, n.Name)),
		}
	}
	return &native.Native{
		Path:         path,
		Role:         string(n.Application()),
		WorkDir:      dir,
		Log:          stderr,
		Seed:         nativeIdentitySeed(seed, n.Name),
		SF:           radio.sf,
		BandwidthKHz: radio.bandwidthHz / 1000,
		CodingRate:   radio.codingRate,
		// A build for a Linux board says so in its settings, and how it is
		// started; everything else about the node is the same.
		Linux:   linux,
		FreqMHz: radio.freqMHz,
	}
}

// linuxLaunch is how a Linux build is started on this node: the node's own
// launch where it has one, the build's otherwise. A node's launch applies only
// to a build that is a Linux program; it does not make a native build one.
func linuxLaunch(n *scenario.Node, path string) *firmware.LinuxLaunch {
	build := firmware.LoadBuildSettings(path).Linux
	if build != nil && n.Firmware.Linux != nil {
		return n.Firmware.Linux
	}
	return build
}
