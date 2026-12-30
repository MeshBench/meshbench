// Starting MeshCore on a whole network, and tearing it down again.
package session

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"weak"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// startFirmware brings real MeshCore up on every node that runs it.
//
// This is the thing the Gio workbench was missing entirely: it built an engine
// and never attached firmware, so nothing relayed and a packet had to be
// injected to make anything happen at all. A simulator that does not run the
// firmware is a channel model with a map on it.
func (s *Sim) startFirmware(st *state.Store, seed uint64) {
	if s.eng == nil || s.starting.Swap(true) {
		return
	}
	s.startFailed = ""
	// The engine and its nodes as they are now, not as they will be when the
	// worker gets to them.
	//
	// This runs on the store's goroutine and the attach does not, so reading
	// s.eng from in there means attaching to whichever network is live by
	// then. Opening a different one while firmware is starting therefore
	// published a node into an engine the clock was already stepping, and the
	// tick waited on a node it had never sent a tick to. The attach belongs to
	// the network that was asked for; if that one has gone, so has the reason
	// to attach to anything.
	eng, nodes := s.eng, s.nodes
	eng.BootSpreadMs = uint32(s.provisioning().StaggerMs)
	s.startedFor, s.startingOnly = weak.Make(eng), nil
	go func() {
		ctx := context.Background()
		// Last of all, once the flag is down: a network changed while this was
		// starting is owed a start of its own, and could not have one until now.
		defer askComeBack(ctx, st)
		defer s.starting.Store(false)
		// Cleared however this ends. Nothing took the job away, so the strip
		// kept "telling every node what it is - 100%" for the rest of the
		// session: a finished job that stays on screen is one somebody waits
		// on, and it hid every job that came after it.
		defer func() { _, _ = st.Do(ctx, "job.done", "firmware") }()
		// A node whose program died is a node to start, not one that is up.
		eng.DetachStopped()
		_, _ = st.Do(ctx, "job.progress", state.Job{
			ID: "firmware", What: "starting firmware on every node"})
		err := eng.AttachNativeProgress(ctx, seed, func(done, total int) {
			// Every tenth node: a verb per node would make the queue the slow
			// part of starting 154 processes.
			if done%10 != 0 && done != total {
				return
			}
			_, _ = st.Do(ctx, "job.progress", state.Job{
				ID: "firmware", What: "starting firmware on every node",
				Done: done, Total: total})
		})
		if err != nil && (errors.Is(err, engine.ErrClosedDuringAttach) || eng.FirmwareCount() == 0) {
			_, _ = st.Do(ctx, "firmware.failed", err.Error())
			return
		}
		// One that did not start is no reason to leave the rest untold.
		s.tellCompanionRadios(eng, nodes)
		at := eng.WallTime()
		if n := provisionAll(eng, nodes, func(n scenario.Node) []state.ProvisionLine {
			return s.provisionLines(n, at)
		}); n > 0 {
			_, _ = st.Do(ctx, "job.progress", state.Job{
				ID: "firmware", What: "telling every node what it is",
				Done: n, Total: n})
			// Time has to move for the firmware to read what was queued at
			// its serial input; the old workbench steps sixty here too.
			_, _ = st.Do(ctx, "sim.settle", nil)
		}
		if err != nil {
			_, _ = st.Do(ctx, "firmware.failed", err.Error())
			return
		}
		_, _ = st.Do(ctx, "firmware.started", nil)
	}()
}

// sayFirmwareFailures reports the nodes this tick gave up on, by name and
// with the reason each one gave.
//
// One line per node, because the two ways a node stops answering want
// different things done about them: a process that has gone is restarted, and
// a node that missed its deadline is a machine with too much on it. A run
// where the whole mesh goes at once - the machine swapping, or every process
// killed together - would otherwise put three hundred lines in the strip, so
// the tail is counted rather than listed.
func sayFirmwareFailures(w *state.World, down []engine.FirmwareFailure) {
	const named = 5
	for i, f := range down {
		if i == named {
			w.WarnOfNetwork(fmt.Sprintf("%d more stopped answering at the same moment",
				len(down)-named))
			return
		}
		w.WarnOfNetwork(fmt.Sprintf(
			"%s stopped answering: %s. The rest of the mesh keeps going; "+
				"start it again from its panel", f.Name, f.Why))
	}
}

// firmwareCount is how many nodes are running firmware right now.
func (s *Sim) firmwareCount() int {
	if s.eng == nil {
		return 0
	}
	return s.eng.FirmwareCount()
}

// firmwareNodeCount is how many of this scenario's nodes run firmware at all -
// not every node, since an SDR observer or an emitter never boots one. Shared
// by firmware.state's own count and anything waiting for a start to finish, so
// the two cannot drift into counting different populations again: comparing
// "running" against every node on a scenario holding an observer never met,
// which is what "56 of 58" forever was.
func (s *Sim) firmwareNodeCount() int {
	n := 0
	for _, node := range s.nodes {
		if node.Kind.RunsFirmware() {
			n++
		}
	}
	return n
}

// firmwareHeld is how many of those are down on purpose - stopped, or out of
// power - which a start of every node leaves down and a wait for it to finish
// must not count on.
func (s *Sim) firmwareHeld() int {
	if s.eng == nil {
		return 0
	}
	return s.eng.KeptDown()
}

// Close shuts the simulation down, firmware included.
//
// Safe on a Sim that never built an engine, because the common shutdown path
// is a workbench closed before anything was loaded.
//
// Called from the workbench's own shutdown goroutine, not the store's, while
// the store can still be running a verb or a tick. The engine is therefore
// taken off the Sim on the store's goroutine, the only one that writes s.eng,
// and closed out here once it is no longer reachable from there. Reading and
// clearing s.eng from this side raced a rebuild assigning it: a close could
// see a half-assigned engine, or see none and leave every node running.
func (s *Sim) Close() { s.CloseContext(context.Background()) }

// CloseContext is Close for a caller holding a context, which bounds the wait
// for the store to hand the engine over.
func (s *Sim) CloseContext(ctx context.Context) {
	d, ok := s.detachOnStore(ctx)
	if !ok {
		// The store has stopped or never ran, so nothing else is touching
		// the Sim. Or it is wedged in a verb past the wait, and then the
		// firmware still has to stop: a process left running is worse than
		// a race with a store that is not moving.
		d = s.detach()
	}
	for _, l := range d.served {
		_ = l.Close()
	}
	if d.eng != nil {
		_ = d.eng.Close()
	}
}

// detached is what Close takes off the Sim to shut down.
type detached struct {
	eng    *engine.Engine
	served map[string]*engine.CompanionLink
}

// detach takes the engine and what is served from it off the Sim and runs
// the teardowns. On the store's goroutine whenever the store is running.
func (s *Sim) detach() detached {
	if s.eng == nil {
		return detached{}
	}
	d := detached{eng: s.eng, served: s.takeAllServed()}
	runTeardowns(s)
	s.eng = nil
	return d
}

// detachOnStore runs detach on the store's goroutine, reporting false when
// there is no running store to run it on.
func (s *Sim) detachOnStore(ctx context.Context) (detached, bool) {
	if s.store == nil || !s.store.Running() {
		return detached{}, false
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	v, err := s.store.Do(ctx, "session.detach", nil)
	if err != nil {
		return detached{}, false
	}
	d, _ := v.(detached)
	return d, true
}

// provisionAll tells every node what it is, as soon as its firmware is up.
//
// This is the step that decides whether scoped traffic relays. A node that has
// not been told its regions holds none, so it drops every scoped packet and
// reports no error - which is what a mesh of three hundred nodes sitting in
// total silence for four minutes looked like. The old workbench does this in attachFirmware;
// this build did it only inside an experiment, so the one path an operator
// actually uses - press play - brought up MeshCore everywhere and told it
// nothing.
//
// The same lines the provisioning panel shows, so what is read and what is
// sent cannot drift apart. On the starting goroutine rather than in a verb,
// because three hundred nodes times seven commands is work proportional to the
// network and that does not belong on the store's thread.
//
// The engine and its nodes are arguments rather than the session's own fields,
// for the reason linksOf takes them: this runs on the attach's goroutine, and
// the session's pair is replaced whole when a network is opened. Told which
// network to configure, it cannot configure a different one.
func provisionAll(eng *engine.Engine, nodes []scenario.Node,
	lines func(scenario.Node) []state.ProvisionLine) int {
	if eng == nil {
		return 0
	}
	done := 0
	for _, n := range nodes {
		en, ok := eng.NodeByName(n.Name)
		if !ok || en.Firmware == nil || publishedCompanion(n) {
			continue
		}
		sent := false
		for _, line := range lines(n) {
			if line.Comment {
				continue
			}
			if err := en.Firmware.Bridge.TypeLine(line.Command); err != nil {
				break
			}
			sent = true
		}
		if sent {
			done++
		}
	}
	return done
}

// publishedCompanion is a board running MeshCore's published companion image,
// which has no console: its serial port carries the companion protocol, or
// nothing, and repeater commands typed into it are bytes the app has to throw
// away. Its name, position and clock come from the app connected to it.
func publishedCompanion(n scenario.Node) bool {
	role := n.Application()
	return n.Firmware.Emulated() && strings.HasPrefix(string(role), string(scenario.RoleCompanionRadio))
}
