package session

import (
	"strings"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// Settings typed at a node that the firmware keeps only in memory until it is
// told to save them.
//
// MeshCore saves a "set" as it takes it, but region changes live in memory
// until "region save": a repeater restarted after "region put" comes back
// without the region. On a bench that restarts nodes for a build change, that
// lost the regions of a test half-way through with nothing said. So the session
// notes what was typed and into which process, and says so: unsaved while that
// process runs, lost once another has replaced it.
type unsavedSettings struct {
	proc  *firmware.Node
	lines []string
}

// unsavedRegionVerbs are the region sub-commands that change what the node
// holds in memory.
var unsavedRegionVerbs = map[string]bool{
	"put": true, "remove": true, "allowf": true, "denyf": true, "home": true, "default": true,
}

// unsavedKind says what a typed line does to settings kept in memory: "keep"
// for one that changes them, "save" for one that writes them, "" otherwise.
func unsavedKind(cmd string) string {
	f := strings.Fields(strings.ToLower(cmd))
	if len(f) < 2 || f[0] != "region" {
		return ""
	}
	switch {
	case f[1] == "save":
		return "save"
	case unsavedRegionVerbs[f[1]]:
		return "keep"
	}
	return ""
}

// noteTyped records a line typed at a node running proc. Runs on the store.
func (s *Sim) noteTyped(node string, proc *firmware.Node, cmd string) {
	kind := unsavedKind(cmd)
	if kind == "" {
		return
	}
	if s.unsaved == nil {
		s.unsaved = map[string]*unsavedSettings{}
	}
	u := s.unsaved[node]
	switch kind {
	case "save":
		delete(s.unsaved, node)
	case "keep":
		// A different process is a fresh start: what was lost has been seen
		// by now, and this is the first unsaved line of the new one.
		if u == nil || u.proc != proc {
			u = &unsavedSettings{proc: proc}
			s.unsaved[node] = u
		}
		u.lines = append(u.lines, strings.TrimSpace(cmd))
	}
}

// unsavedFor is what a node holds unsaved now, and what a restart has lost.
func (s *Sim) unsavedFor(node string, proc *firmware.Node) (unsaved, lost []string) {
	u := s.unsaved[node]
	if u == nil {
		return nil, nil
	}
	if proc != nil && u.proc == proc {
		return u.lines, nil
	}
	return nil, u.lines
}
