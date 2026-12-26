package main

import (
	"cmp"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// build puts a node on the build and the wiring the board gives it, and says
// whether that changed anything.
//
// A node's own wiring is only taken once it is on a Linux program, so the
// build goes first; the build is then asked for again, which restarts the node
// if it had already started on its build's wiring. A refused wiring leaves the
// rest of the board alone: the build may only be missing from this computer.
func (bb *Breadboard) build(n *BoardNode, have BoardNode) (bool, Result) {
	// An observer listens and runs no MeshCore, so it has no build.
	if n.Build == "" {
		return false, Result{OK: true}
	}
	p := map[string]any{"node": inward(n.Name), "version": n.Build}
	if n.Board != "" {
		p["board"], p["role"] = n.Board, cmp.Or(n.Role, boardRole[n.Kind])
	}
	changed := have.Build != n.Build || have.Board != n.Board || have.Role != n.Role
	if changed {
		if r := bb.call("node.set_firmware", p); !r.OK {
			return false, r
		}
	}
	if sameWiring(have.Linux, n.Linux) {
		return changed, Result{OK: true}
	}
	own := map[string]any{"node": inward(n.Name), "linux": false}
	if n.Linux != nil {
		own["linux"] = n.Linux
	}
	if r := bb.call("node.linux", own); !r.OK {
		n.Linux = have.Linux
		return changed, Result{OK: true}
	}
	return true, bb.call("node.set_firmware", p)
}

func sameWiring(a, b *firmware.LinuxLaunch) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
