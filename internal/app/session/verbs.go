// Control verbs, registered on the store.
//
// The parity test in 12.9 is generated from what is registered here rather
// than from a list in a document, which was already wrong by three verbs.
package session

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Register wires the control verbs onto the store. Only the few the new
// UI needs so far; the rest arrive as their panels do, and the parity test in
// 12.9 is generated from what is registered here.
func Register(st *state.Store, s *Sim) {
	s.store = st
	st.HandleInternal("session.detach", func(_ *state.World, _ any) (any, error) {
		return s.detach(), nil
	})
	registerSimControl(st, s)
	registerJournal(st, s)
	registerUI(st, s)
	registerRunNeeds(st, s)
	registerChannels(st, s)
	registerScores(st, s)
	registerExcessLoss(st, s)
	registerPinnedLinks(st, s)
	registerConsole(st, s)
	registerRegionsReadback(st, s)
	registerLogs(st, s)
	registerRunKind(st, s)
	registerUnverifiedWiring(st, s)
	registerNodeWindow(st, s)
	registerNodesBulk(st, s)
	registerGPU(st, s)
	registerLockstep(st, s)
	registerTileCache(st, s)
	registerTerrainPrefetch(st, s)
	registerTerrainConsent(st, s)
	registerJobList(st)
	registerSessionList(st)
	registerBasemap(st, s)
	registerPacket(st, s)
	registerPacketJourney(st, s)
	registerTestResults(st, s)
	registerImport(st, s)
	registerSchedule(st, s)
	registerUIVerbs(st, s)
	registerKeepAbove(st, s)
	registerKeepEvents(st, s)
	registerPresetsAndPlace(st, s)
	registerCompanion(st, s)
	registerMeshCLI(st, s)
	registerNodeDebug(st, s)
	registerRFMode(st, s)
	registerRFRealism(st, s)
	registerRFEnvironment(st, s)
	registerRadioReconcile(st, s)
	runDomainRegistrars(st, s)
	registerCheckpoint(st, s)
	// The same path as opening, with nothing in it. Everything downstream -
	// the engine, the tick, the readouts - is built the same way, because a
	// blank network that took a different route through this would be a
	// second kind of session with its own set of things that were not set.
	st.Handle("project.new", func(w *state.World, p any) (any, error) {
		s.installFn(st, w, Loaded{}, "a blank network")
		// Somewhere to start, if a place was named.
		//
		// A blank network with no nodes has nothing to frame the map on, and
		// a map framed on nothing is the middle of the Atlantic. The place
		// is looked up the same way a study area is, so "Fife" means the
		// same thing in both.
		place, _ := stringField(p, "place")
		if strings.TrimSpace(place) == "" {
			w.Say("a blank network - place nodes with the map's place tool")
			return map[string]any{"nodes": 0}, nil
		}
		w.Say("looking up " + place)
		// The place becomes the study area, and the map is framed on it.
		//
		// Both, because they are the same wish: somebody starting a network
		// in Fife wants to see Fife and wants what they build measured
		// against it. The search runs through the same verbs the Import
		// panel uses, so a place means the same thing everywhere - and a
		// name already searched for is taken from what that search found
		// rather than asked of the geocoder twice.
		go func() {
			ctx := context.Background()
			if !s.knowsArea(place) {
				if _, err := st.Do(ctx, "boundary.set",
					map[string]any{"query": place}); err != nil {
					_, _ = st.Do(ctx, "ui.said", "no place called "+place+
						" - the map stays where it was")
					return
				}
			}
			if _, err := st.Do(ctx, "boundary.accept",
				map[string]any{"name": place}); err != nil {
				_, _ = st.Do(ctx, "ui.said", err.Error())
				return
			}
			// Framed by the map itself, which is the only thing that knows
			// how many pixels it has to frame it in.
			_, _ = st.Do(ctx, "map.fit", nil)
		}()
		return map[string]any{"nodes": 0, "place": place}, nil
	})
	st.Handle("project.open", func(w *state.World, p any) (any, error) {
		path := primaryString(p, "path")
		f, err := LoadFixture(path)
		if err != nil {
			return nil, err
		}
		s.installFn(st, w, f, path)
		// The camera goes to what was just opened, on the open rather than on
		// the first play. A network opened onto a camera that was somewhere
		// else is a blank map with a node count beside it, and the first thing
		// somebody following the documentation concludes is that nothing
		// happened - before there is any traffic to make the point. Waiting
		// for play would leave that same blank map through every step between
		// the two. Nothing else moves the camera on an open, so this cannot
		// fight an intention; a script that wants to be elsewhere says so
		// afterwards with map.centre.
		if s.needUI() == nil {
			s.ui.FitMapOnOpen()
		}
		// No link count: the links are measured behind this, so it was always
		// 0 beside a status bar about to say 679. links.set says the count.
		areas := "areas"
		if len(f.areas) == 1 {
			areas = "area"
		}
		w.Say(fmt.Sprintf("opened %s: %d nodes, %d %s; measuring the links",
			path, len(f.nodes), len(f.areas), areas))
		return map[string]any{
			"opened": path, "nodes": len(f.nodes), "links": len(w.Links),
		}, nil
	})

	// install puts a loaded network in place: the world's copy of it, the
	// engine, and the tick that drives both.
	installBody := func(st *state.Store, w *state.World, f Loaded, path string) {
		// The clock stops before the network under it is taken away.
		//
		// Not a courtesy: the engine about to be replaced is the one the tick
		// is stepping and the one whose firmware processes are about to be
		// stopped, and leaving the run going means the next tick steps a
		// network nobody asked for with an attach possibly still landing in
		// it. Said out loud, because a run that stops on its own without
		// saying so is the same silence as one that stops for a bad reason.
		if w.Playing || w.RunUntilMs != 0 {
			w.Playing, w.RunUntilMs = false, 0
			w.Say("paused: the run was still going, and it belonged to the network being replaced")
		}
		if n := s.firmwareCount(); n > 0 {
			w.Say(fmt.Sprintf("stopping firmware on %d node(s) - they belong to the network being replaced", n))
		}
		w.Nodes, w.Areas, w.MarginKm = f.nodes, f.areas, f.margin
		// The geometry an import filters by, from the same areas the panels
		// show. Only the world's list was replaced here, so the two came
		// apart: a network opened with Scotland and Ireland as its study area
		// said so in the Import panel and then fetched the whole feed, and a
		// blank network started after Fife had been accepted said "no study
		// area" and still fetched only Fife.
		s.areas = boundariesOf(f.areas)
		w.DismissOfNetwork()
		w.Sends, w.Assertions = f.sends, f.assertions
		s.pinned, w.PinnedLinks = f.links, f.links
		seed, freq := f.seed, f.freqMHz
		if seed == 0 {
			seed = defaultSeed
		}
		if freq <= 0 {
			freq = defaultFreqMHz
		}
		w.Seed = seed
		s.clock.load(f.starts, f.zone)
		defer s.publishClock(w)
		if f.excessDB != nil {
			s.excessLossDB, s.excessSet = *f.excessDB, true
		}
		// Every blank network and every open passes through here, so this is
		// the one place the name can be recorded without a second route
		// leaving it stale.
		w.Project = path

		// Build the engine, but do not ask it for margins here.
		//
		// A margin is a path loss, and a path loss over real terrain is a
		// profile sampled along the ground. 48,000 of them is minutes, and
		// this handler runs on the store's goroutine with the window not yet
		// open - which is exactly how the first attempt produced an
		// application that never appeared. So: a job, and a map that draws
		// proximity links until the real ones arrive.
		s.buildSeeded(f.scene, freq, seed)
		// Another network, not a change to this one: its firmware starts when
		// somebody presses play.
		s.comeBack, s.removed = false, nil
		s.forgetEdits(w)
		// Nor are its companions this one's. A node of the same name had the
		// last network's connection and everything said over it.
		for name := range s.comps {
			s.dropCompanion(name)
		}
		s.publishCompanions(w)
		s.leaveResults(w)
		runReplaced(s, w)
		// The term the build settled on, now rather than at the first tick:
		// a network opened and not yet run showed 0 dB in Validate and Live
		// feed while Simulation said 25.1.
		w.ExcessLossDB, w.Calibrated = s.excessLossDB, s.excessSet
		w.Links = nil
		// Nothing in it is running yet. Left as they were, nodes of the same
		// name went on reading "running" until the clock next moved.
		w.Stats = s.nodeStats(nil)
		// Always through warm, never a shortcut off a carried matrix: a
		// carry-in - in-process or from disk under this geometry's
		// fingerprint - primes the cache but is not proof every pair is
		// still good, since a firmware node's real radio configuration can
		// diverge from the baseline figures the matrix was measured
		// against. warm is fast when the carry-in already covers most of
		// it - pathLoss checks the cache first - and it is the only thing
		// that gets to say the matrix is complete.
		s.warm(st, len(f.scene))
		// One engine step per tick. Step is the engine's own unit of time
		// and takes its size from the config, so the store paces it rather
		// than redefining it.
		w.Tick = func(tickMs uint32) {
			w.FirmwareRunning, w.FirmwareStarting = s.firmwareCount(), s.starting.Load()
			w.CapturePath = s.capturingTo()
			// A sweep cell paces its own engine against wall time and counts on
			// that pacing. Stepping it again here would not make the run
			// faster - it would make its airtime accounting wrong - so while a
			// cell owns the clock this only reads.
			if !s.benchOwnsTheClock() {
				s.stepTick(w, tickMs)
			}
			// A rebuild anywhere leaves the matrix cold; this is the one
			// place every run passes through, so it is where the warm is
			// made certain rather than remembered at nine call sites.
			if s.cold && len(s.nodes) >= 10 {
				s.warm(st, len(s.nodes))
			}
			// A pair profiled outside a warm is a tick that just paid a
			// terrain walk it was not expecting to - the stall that once
			// read as the run having simply stopped. Said only once the
			// pairs are no longer moving because a warm is expected to be
			// mid-flight; the warming chip already covers that case.
			if eng := s.liveEngine(); eng != nil {
				if lp := eng.LiveProfiles(); lp > s.lastLiveProfiles {
					delta := lp - s.lastLiveProfiles
					s.lastLiveProfiles = lp
					if !s.warming() {
						w.Say("measured " + counted(int(delta), "link") + " again during the run, because " +
							"a node's radio settings changed; Recompute measures them all")
					}
				}
				// A node that stops answering used to freeze the run
				// silently, in two ways: runFirmware returned on the first
				// Bridge call that failed, so nothing after it in node order
				// ever ticked again, and the wait for an acknowledgement had
				// no deadline, so a node that never answered stopped this
				// goroutine and every verb and frame behind it. Both end the
				// tick now; this is where that gets said, so "why has it gone
				// quiet" has an answer.
				down := eng.FirmwareFailures()
				if len(down) > 0 {
					s.taint(fmt.Sprintf("%s missed a tick's deadline and was dropped, so which nodes "+
						"took part depended on how loaded this machine was", down[0].Name))
				}
				sayFirmwareFailures(w, down)
			}
			// The same question again: with the engine gone the clock does
			// not advance, and the last time it reached is the truthful
			// thing to leave on the world.
			if eng := s.liveEngine(); eng != nil {
				w.NowMs = eng.NowMs()
			}
			// Anything a split-out domain must re-describe every step - a
			// client attaching to a served observer is not a verb, so the
			// fact is re-read here rather than trusted from the last one.
			runTicks(s, w)
			// Every open console gets the clock before the step that will
			// produce the lines it stamps.
			for _, buf := range s.consoles {
				buf.SetNow(w.NowMs)
			}
			// And the one being looked at is re-read after it. A reply lands
			// in the buffer when the firmware's loop runs, which is now -
			// published only on the next console.type, every answer appeared
			// one command late, which reads as a console that does not answer.
			if w.ConsoleNode != "" {
				w.Console = s.consoleLines(w.ConsoleNode, w.Console)
			}
			// And every other console a window is showing, so each window
			// keeps up with its own node rather than only the last one typed at.
			s.refreshConsoles(w)
			// And the output pane, for the same reason. Its source is a file
			// the emulator is still writing, so a pane that read it once shows
			// a board that stopped talking the moment it was opened.
			if len(w.Outputs) > 0 {
				s.refreshOutput(w)
			}
			w.RFMode = string(rfModeOf(s.rfMode))
			// The calibration the model is running with, and whether it was
			// fitted or left at the default. A margin's provenance travels
			// with the margin or the panel showing it has to guess.
			w.ExcessLossDB, w.Calibrated = s.excessLossDB, s.excessSet
			w.RFRealism = s.realism
			w.RFEnvironment = s.envDir
			w.CoverageCells = s.covCells
			// The readouts - tail conversion, per-node bridge stats, trail
			// scan - are for human eyes, and eyes read at ten hertz. Doing
			// them on every 10 ms step was a tenth of the tick spent
			// re-describing a table nobody could have re-read yet - and the
			// tick paces the engine's clock, so readout cost was simulation
			// slowness. A paused or hand-stepped run refreshes every tick,
			// because a person stepping once is looking straight at it.
			if !w.Playing || time.Since(s.lastReadout) >= 100*time.Millisecond {
				s.lastReadout = time.Now()
				s.refreshReadouts(w)
			}
		}

		// The RF facts are published on ticks, and ticks wait for play - but
		// the chrome's mode chip and caveat line are read the moment the
		// window opens, and a waveform preference wearing a calculated label
		// is a lie about what the next run will do.
		w.RFMode = string(rfModeOf(s.rfMode))
		w.KeepAbove = s.keepAbove()
		w.RFRealism = s.realism
		w.RFEnvironment = s.envDir
		w.CoverageCells = s.covCells
	}
	s.installFn = installBody
	registerClockVerbs(st, s)
	registerComeBack(st, s)
	registerRemovedNodes(st, s)
	registerEditHistory(st, s)
	registerDuplicateNode(st, s)
	registerWarnings(st)
	st.Handle("links.recompute", func(w *state.World, _ any) (any, error) {
		// Also the verb a node move calls when the drag ends, so dragging a
		// node across a country does not recompute every frame of the drag.
		if s.eng != nil {
			s.eng.ForgetMissingGround()
		}
		s.warm(st, len(w.Nodes))
		return map[string]any{"warming": true}, nil
	})
	st.HandleInternal("links.set", func(w *state.World, p any) (any, error) {
		m, ok := p.(measuredLinks)
		if !ok {
			return nil, wrongCallback("links.set")
		}
		if m.replaced != nil && m.replaced() {
			return map[string]any{"links": len(w.Links)}, nil
		}
		links := m.links
		w.Links = links
		// What was heard is compared with these links now, not with the ones
		// it was fetched against.
		if len(w.Observed) > 0 {
			w.Residuals = s.residualsOf(w.Observed, links, w.Nodes)
		}
		if len(w.Nodes) > 0 {
			w.Say(counted(len(links), "link") + " measured")
		}
		// The budget is about a link, so it cannot exist before the links do.
		// Asking for it on a timer at startup gave an empty panel, because
		// measuring 48,000 path losses takes longer than any timer worth
		// guessing at.
		at := -1
		for i := range w.Nodes {
			if w.Nodes[i].Selected {
				at = i
				break
			}
		}
		w.Budgets = s.budgetsFor(at, links)
		s.bringFirmwareBack(st, w)
		return map[string]any{"links": len(links)}, nil
	})
	registerJobControl(st)
	registerBudgetVerbs(st, s)

	registerBenchVerbs(st, s)
	registerUSBVerbs(st, s)
	registerFirewall(st)
	registerUSBBlankVerbs(st, s)
	registerRadioVerbs(st, s)
	registerReplayVerbs(st, s)
	registerTrafficVerbs(st, s)
	registerRunAndPlanVerbs(st, s)
	registerImportFeedVerbs(st, s)
	registerNodeFirmwareVerbs(st, s)
	registerPreviousFirmware(st, s)
	registerNodeOutput(st, s)
	registerOutputSave(st, s)
	registerConnectList(st, s)
	registerNodeCard(st, s)
	registerNodeOutputWindow(st, s)
	st.Handle("session.describe", func(w *state.World, _ any) (any, error) {
		return map[string]any{
			"nodes": len(w.Nodes), "seed": w.Seed, "now_ms": w.NowMs,
			"playing": w.Playing,
		}, nil
	})
	// Last, because it reads what everything above has registered.
	excludeInternalFromJournal(st)
}

// counted is a number of things, said as somebody would: "1 link", "2 links".
func counted(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}
