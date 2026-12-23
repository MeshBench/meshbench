// Talking to one node's firmware.
//
// The Gio build had no firmware console at all. Its "Console" panel is the
// event log filtered to the selected node, which answers "what did this node
// send" but not "what did this node say" - and the second question is the one
// somebody asks when a node is not doing what its configuration claims.
package session

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/console"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// consoleFor returns the buffer attached to a node's firmware, attaching one
// on first use.
//
// Keyed on the bridge as well as the name, so a node whose firmware has been
// restarted gets a fresh buffer rather than one still holding the dead
// process's output - which reads as a node that has stopped talking.
func (s *Sim) consoleFor(name string) (*console.Buf, error) {
	if s.eng == nil {
		return nil, fmt.Errorf("no network loaded")
	}
	n, ok := s.eng.NodeByName(name)
	if !ok {
		return nil, noSuchNode(name)
	}
	if n.Firmware == nil {
		// Most often the run has not started, or this node was stopped; the
		// console comes with the firmware, whatever kind of node it is.
		return nil, fmt.Errorf("%s has no firmware running, so no console "+
			"yet: press Play, or start the node from its More tab", name)
	}
	if s.consoles == nil {
		s.consoles = map[string]*console.Buf{}
	}
	buf, seen := s.consoles[name]
	if !seen || buf.Bridge != n.Firmware.Bridge {
		buf = &console.Buf{Bridge: n.Firmware.Bridge, Defmt: defmtFor(n.Firmware.Backend)}
		// The clock at the moment it is attached, not at the next step: a
		// buffer created by the very command being typed would otherwise
		// stamp that line 0.000 whatever the run had reached.
		buf.SetNow(s.eng.NowMs())
		n.Firmware.Bridge.Console(buf)
		s.consoles[name] = buf
	}
	return buf, nil
}

func registerConsole(st *state.Store, s *Sim) {
	s.handleInput(st, "console.type", func(w *state.World, p any) (any, error) {
		var name, cmd string
		if m, ok := p.(map[string]any); ok {
			name, _ = m["node"].(string)
			cmd, _ = m["command"].(string)
		}
		if name == "" || cmd == "" {
			return nil, fmt.Errorf("console.type needs a node and a command")
		}
		buf, err := s.consoleFor(name)
		if err != nil {
			return nil, err
		}
		mark := buf.Mark()
		buf.Echo(cmd)
		n, _ := s.eng.NodeByName(name)
		if err := n.Firmware.Bridge.TypeLine(cmd); err != nil {
			return nil, err
		}
		s.noteTyped(name, n.Firmware, cmd)
		// The reply arrives when the engine next steps. Playing, the ticker
		// does that within milliseconds and the tick republishes the console.
		// Paused, nothing would ever step - so a typed command answered with
		// silence until somebody pressed play, which reads as a console that
		// does not answer. The old workbench steps sixty after typing; the
		// same here, but only when paused: waiting for the ticker from the
		// ticker's own goroutine is waiting for yourself, and with
		// fifty-eight firmware processes it blocked every verb for seconds.
		s.settleForReply(w)
		paused := s.pausedFor(w)
		if paused != "" {
			buf.Note(paused)
		}
		showConsole(w, name, buf.Snapshot())
		_ = mark
		out := map[string]any{
			"node": name, "sent": cmd,
			"note": "the reply lands when the engine next steps; read it with console.read",
		}
		if paused != "" {
			out["paused"] = paused
		}
		return out, nil
	})

	st.Handle("console.read", func(w *state.World, p any) (any, error) {
		name := soleString(p)
		if m, ok := p.(map[string]any); ok {
			name, _ = m["node"].(string)
		}
		buf, err := s.consoleFor(name)
		if err != nil {
			return nil, err
		}
		showConsole(w, name, buf.Snapshot())
		// The scrollback itself, not a count of it.
		//
		// It reported only how many lines there were, which is exactly the
		// thing a caller already knows it does not know. The tail rather than
		// all of it: a node that has been running for an hour has thousands,
		// and nobody reads the first one.
		tail := w.Console
		if n := 200; len(tail) > n {
			tail = tail[len(tail)-n:]
		}
		return map[string]any{
			"node": name, "lines": len(w.Console), "tail": tail,
		}, nil
	})
}

// defmtFor is the format strings of the build a node runs, read from the ELF
// its build names as its symbols, or nil. Read once per run: the console is
// made when the run starts and the table does not change under it.
func defmtFor(b firmware.Backend) *console.DefmtTable {
	em, ok := b.(*emulated.EmulatedNode)
	if !ok || em.Image == "" {
		return nil
	}
	sym := firmware.LoadBuildSettings(em.Image).Symbols
	if sym == "" {
		return nil
	}
	t, err := console.LoadDefmt(sym)
	if err != nil {
		return nil
	}
	return t
}
