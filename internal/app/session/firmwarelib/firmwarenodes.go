// What each node runs, and what it remembers between runs.
//
// The two verbs an operator reaches for either side of a comparison, and the
// only two here that write to a node rather than to the library: one decides
// which build a node starts, the other takes away everything it learned last
// time so a changed default is actually reached.
package firmwarelib

import (
	"context"
	"fmt"
	"github.com/MeshBench/meshbench/internal/firmware"
	"os"
	"path/filepath"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func registerFirmwareNodes(st *state.Store, s *session.Sim) {
	st.Handle("firmware.set", func(w *state.World, p any) (any, error) {
		version, _ := session.StringField(p, "version")
		node, _ := session.NamedField(p, "node")
		names := namedNodes(p)
		role, _ := session.NamedField(p, "role")
		role = firmware.CanonicalRole(role)
		if version == "" {
			return nil, fmt.Errorf("firmware.set needs a version")
		}
		// The board travels with the version here as it does on
		// node.set_firmware, because a board image is not a build on its own:
		// it is that image for that hardware. Dropped, it pinned a board node
		// to a host build and the start then failed asking for a native build
		// of a version that has none, which sends the reader to build MeshCore
		// from source over a field they had passed and we had ignored.
		//
		// Presence, not emptiness, and this is the one place it differs from
		// the single-node verb. There, an absent board means a host build and
		// clears whatever the node had. Here the same rule would make
		// `firmware.set {"version": ...}` across a mesh silently convert every
		// emulated node to native, which is the fault above with the sign
		// flipped and three hundred nodes behind it. So absent leaves the
		// board alone, and an explicit empty string is how a node is moved
		// back to a build for this machine.
		m, _ := p.(map[string]any)
		board, setBoard := m["board"].(string)
		// What the build is for, where that can be known. A pin that a node
		// cannot start is not made, and is said: a repeater build pinned
		// across a mesh with no role filter used to take on the companions
		// too, answer nodes: 24, and start eighteen.
		forRoles := rolesFor(s, version)
		var mismatched []string
		// Which of the pinned nodes are running now, and on what board: a pin
		// changes what a node starts with next time, and nothing about the
		// process it is running. Said, because a fleet pinned and nothing
		// changed on the air read as the pin having failed.
		apply, _ := m["apply"].(bool)
		type pinnedNode struct{ name, board string }
		var running []pinnedNode
		n := s.UpdateNodes(w, func(n *scenario.Node, row *state.Node) bool {
			if node != "" && n.Name != node {
				return false
			}
			if names != nil && !names[n.Name] {
				return false
			}
			// The role a node runs under, not the role it has been pinned
			// to: a node with no build chosen yet has an empty one, and
			// those are exactly the nodes being asked about.
			if role != "" && session.NodeRole(*n) != role {
				return false
			}
			if len(forRoles) > 0 && !forRoles[session.NodeRole(*n)] {
				mismatched = append(mismatched, n.Name+" ("+session.NodeRole(*n)+")")
				return false
			}
			n.Firmware.Version = version
			if setBoard {
				n.Firmware.Board = board
			}
			// And the engine, which holds its own copy of every spec and is
			// the one that actually starts a process. Without this the
			// library, the row and the message all agree with each other and
			// the run asks for whatever the network was opened with.
			if s.Engine() != nil {
				s.Engine().PinFirmware(n.Name, version)
				if setBoard {
					// The role is the filter here, not a value to write, so
					// the node keeps the one it has.
					s.Engine().PinBoard(n.Name, board, "")
				}
			}
			// And the row, decided here rather than by a second walk with a
			// filter of its own: the one that used to be here honoured the
			// node name and ignored the role, so pinning a build to the
			// repeaters drew the whole mesh as running it.
			if row != nil {
				row.Firmware = version
			}
			if eng := s.Engine(); eng != nil {
				if en, ok := eng.NodeByName(n.Name); ok && eng.FirmwareOf(en) != nil {
					running = append(running, pinnedNode{n.Name, n.Firmware.Board})
				}
			}
			return true
		})
		said := version
		if setBoard && board != "" {
			said += " on " + board
		}
		w.Say(fmt.Sprintf("%s set to %s", counted(n, "node"), said))
		if len(mismatched) > 0 {
			w.Say(fmt.Sprintf("%d nodes not pinned: %s is a %s build, and they are not: %s",
				len(mismatched), version, joinRoles(forRoles), strings.Join(mismatched, ", ")))
		}
		out := map[string]any{
			"version": version, "nodes": n, "considered": len(s.Nodes()),
			"mismatched": len(mismatched),
		}
		if apply {
			for _, r := range running {
				if err := s.Reflash(context.Background(), st, r.name,
					session.Build{Version: version, Board: r.board}, w.Seed); err != nil {
					return nil, err
				}
			}
			out["restarted"] = len(running)
			if len(running) > 0 {
				w.Say(fmt.Sprintf("%s restarting on it", counted(len(running), "running node")))
			}
		} else {
			out["running_unchanged"] = len(running)
			if len(running) > 0 {
				note := fmt.Sprintf("pinned, and it takes effect when each node next starts: "+
					"%d running nodes are still on their old build until then; apply: true restarts them now",
					len(running))
				out["note"] = note
				w.Say(note)
			}
		}
		// Echoed only when it was asked for, so a caller can tell "left the
		// board alone" from "set it to a host build".
		if setBoard {
			out["board"] = board
		}
		return out, nil
	})

	st.Handle("firmware.wipe", func(w *state.World, _ any) (any, error) {
		root := nodeStorageRoot()
		if root == "" {
			return nil, fmt.Errorf("no node storage directory")
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			if os.IsNotExist(err) {
				return map[string]any{"wiped": 0}, nil
			}
			return nil, err
		}
		n := 0
		for _, e := range entries {
			if err := os.RemoveAll(filepath.Join(root, e.Name())); err == nil {
				n++
			}
		}
		// And the cards kept somewhere else. A node handed a card of its own
		// choosing has its storage outside this directory, so wiping the
		// directory leaves it holding everything it was supposed to forget -
		// which is the one case where "wiped every node" would be a lie.
		cards := s.WipeCardsOutside(root)
		w.Say(fmt.Sprintf("wiped %d nodes' stored settings and %d cards kept elsewhere",
			n, cards))
		return map[string]any{"wiped": n, "root": root, "cards": cards}, nil
	})
}

// namedNodes is the nodes parameter as a set, nil where none was given.
func namedNodes(p any) map[string]bool {
	m, _ := p.(map[string]any)
	list, ok := m["nodes"].([]any)
	if !ok {
		return nil
	}
	out := map[string]bool{}
	for _, v := range list {
		if name, ok := v.(string); ok {
			out[name] = true
		}
	}
	return out
}

// nodeStorageRoot is where nodes keep what they remember between runs.
func nodeStorageRoot() string {
	if v := os.Getenv("MESHBENCH_NODEFS"); v != "" {
		return v
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "meshbench", "nodefs")
}

// counted is a number of things, said as somebody would: "1 node", "2 nodes".
func counted(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}
