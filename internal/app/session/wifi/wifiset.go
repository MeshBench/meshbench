package wifi

import (
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
)

// registerWiFiSet is the one switch the workbench offers on a board's Wi-Fi:
// whether the board's own connections go out through this computer. What
// the board does once they can, an observer's broker or anything else, is
// set up on the board, from its console, as it would be on a real one.
func registerWiFiSet(st *state.Store, s *session.Sim) {
	st.Handle("wifi.set", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, session.BadParams("wifi.set needs a node")
		}
		on, ok := session.BoolOf(p, "access")
		if !ok {
			return nil, session.BadParams("wifi.set needs access: true to let the board's connections out, false to close them")
		}
		i, found := s.NodeIndex(name)
		if !found {
			return nil, session.NoSuchNode(name)
		}
		node := &s.Nodes()[i]
		if b, err := hw.BoardByName(node.Firmware.Board); err != nil || b.QEMU == nil {
			return nil, session.BadParams("%s is not an emulated ESP32 board, so it has no Wi-Fi the workbench reaches", name)
		}
		restarted := false
		if eng := s.Engine(); node.WiFiAccess != on {
			node.WiFiAccess = on
			if eng == nil {
				return map[string]any{"node": name, "access": on, "restarted": false}, nil
			}
			eng.SetWiFiAccess(name, on)
			// The emulator's network is fixed when it starts, so a running
			// board restarts to take the change. Its flash is kept, as a
			// board's is across a power cycle.
			if n, ok := eng.NodeByName(name); ok && n.Firmware != nil {
				why := "its Wi-Fi changes only when it restarts"
				if err := s.StopFirmware(w, name, why); err != nil {
					return nil, err
				}
				if err := s.StartFirmware(w, name, why); err != nil {
					return nil, err
				}
				restarted = true
			}
		}
		return map[string]any{"node": name, "access": on, "restarted": restarted}, nil
	})
}
