package engine

import (
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// adopt hands a node that has finished starting to the engine, and reports
// whether the engine took it.
//
// The check and the assignment are one critical section on purpose. Split, the
// window between them is exactly where Close walks the node list, finds this
// node still empty, closes nothing, and leaves the process the assignment is
// about to store behind for the life of the workbench.
//
// with is the build the process was started on, handed over rather than read
// here: a build chosen while the node was starting is already on the node, and
// reading that called the old build the new one.
func (e *Engine) adopt(i int, fw *firmware.Node, bootOffsetMs uint32, with scenario.FirmwareRef) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return false
	}
	e.nodes[i].Firmware = fw
	e.nodes[i].startedWith, e.nodes[i].startedAt = with, e.firmwareAt
	e.forgetModem(e.nodes[i])
	setReceiver(fw.Backend, e.wallLocked())
	// The node's own clock starts at its boot offset whenever it starts, and
	// runs on from there with the run's. One started part-way through a run -
	// restarted, or started on its own - was otherwise asked to catch up the
	// whole run in its first tick, which a board under an emulator cannot do
	// inside a tick's deadline once the run is a few minutes old. Wrapping
	// arithmetic, as the tick's own sum is.
	e.nodes[i].BootOffsetMs = bootOffsetMs - e.firmwareAt
	// A new process: whatever the last one did, this one has not stopped
	// answering, and a mark left from it kept the node from ever being ticked.
	delete(e.firmwareDown, e.nodes[i].specRef().Name)
	return true
}

// FirmwareOf is the process a node is running now, read under the lock that
// adopt and Detach write it under. A caller that read the field straight off
// the node twice could find it there the first time and gone the second, when
// a build change stopped the node in between: that was a crash in the
// readouts, which run on the store's goroutine while a worker restarts nodes.
func (e *Engine) FirmwareOf(n *Node) *firmware.Node {
	e.mu.Lock()
	defer e.mu.Unlock()
	return n.Firmware
}

// Detach takes a node's process off it and returns what it was, so the caller
// closes the process it actually removed and no reader sees half of the change.
func (e *Engine) Detach(n *Node) *firmware.Node {
	e.mu.Lock()
	defer e.mu.Unlock()
	fw := n.Firmware
	n.Firmware = nil
	return fw
}

// StartedWith is the build a node's running process was started on, and false
// for a node running nothing.
func (e *Engine) StartedWith(n *Node) (scenario.FirmwareRef, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return n.startedWith, n.Firmware != nil
}

// RunningForMs is how much of the run a node's running process has been there
// for, and zero for a node running nothing. A node is given its settings after
// it starts, so one that has only just come up is not yet what it will be.
func (e *Engine) RunningForMs(n *Node) uint32 {
	e.mu.Lock()
	defer e.mu.Unlock()
	if n.Firmware == nil {
		return 0
	}
	return e.firmwareAt - n.startedAt
}

// StoppedAnswering is why a node's firmware was dropped from the run, and false
// for one that is still in it. The node keeps its process until somebody takes
// it off, so a reader that asked only whether there was one saw a node whose
// program had died an hour ago as running, and refused to start it.
func (e *Engine) StoppedAnswering(name string) (string, bool) {
	e.noteGone()
	e.mu.Lock()
	defer e.mu.Unlock()
	why, down := e.firmwareDown[name]
	return why, down
}

// DetachStopped takes the processes that stopped answering off their nodes and
// closes what is left of them, so a start finds those nodes empty. Named nodes
// only, or every one when none is named.
func (e *Engine) DetachStopped(names ...string) {
	e.noteGone()
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	var gone []*firmware.Node
	e.mu.Lock()
	for _, n := range e.nodes {
		name := n.specRef().Name
		if _, down := e.firmwareDown[name]; !down || n.Firmware == nil || (len(want) > 0 && !want[name]) {
			continue
		}
		gone = append(gone, n.Firmware)
		n.Firmware = nil
	}
	e.mu.Unlock()
	for _, fw := range gone {
		_ = fw.Close()
	}
}
