package bluetooth

import (
	"fmt"
	"sort"
	"strconv"
	"sync"

	"github.com/MeshBench/meshbench/internal/app/resource"
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	ble "github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// connections are the workbench's Bluetooth links, by node.
type connections struct {
	mu    sync.Mutex
	links map[string]*connection
}

func registerBluetooth(st *state.Store, s *session.Sim) {
	conns := &connections{links: map[string]*connection{}}
	say := sayer(st)

	st.Handle("bluetooth.connect", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, fmt.Errorf("bluetooth.connect needs a node")
		}
		pin, havePIN, err := pinField(p)
		if err != nil {
			return nil, err
		}
		eng := s.LiveEngine()
		n, found := eng.NodeByName(name)
		if !found || n.Firmware == nil {
			return nil, fmt.Errorf("%s is not running", name)
		}
		air := airOf(n)
		if air == nil {
			if why := unknownBluetooth(n); why != "" {
				return nil, fmt.Errorf("%s: %s", name, why)
			}
			return nil, fmt.Errorf("%s has no Bluetooth to connect to: it runs a build "+
				"without it", name)
		}
		conns.mu.Lock()
		if old, ok := conns.links[name]; ok && old.active() && old.eng == eng {
			conns.mu.Unlock()
			return nil, fmt.Errorf("%s is already connected, or connecting; "+
				"bluetooth.disconnect it first", name)
		}
		c := &connection{node: name, eng: eng, state: stateConnecting, typed: make(chan uint32, 1)}
		conns.links[name] = c
		conns.mu.Unlock()
		ask, _ := session.BoolField(p, "ask")
		go c.run(air, c.passkeyFor(pin, havePIN, ask, say), say)
		w.Say(fmt.Sprintf("%s: connecting over Bluetooth", name))
		return c.view(), nil
	})

	s.AddConnections(func() []session.Connection { return conns.open(s.LiveEngine()) })
	conns.registerPIN(st)
	conns.registerUpdate(st, s.LiveEngine, say)

	st.Handle("bluetooth.state", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		out := conns.boards(s.LiveEngine(), name)
		out["paused"] = !w.Playing
		return out, nil
	})

	st.Handle("bluetooth.disconnect", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, fmt.Errorf("bluetooth.disconnect needs a node")
		}
		conns.mu.Lock()
		c, ok := conns.links[name]
		conns.mu.Unlock()
		if !ok || !c.active() {
			return nil, fmt.Errorf("%s has no Bluetooth connection", name)
		}
		go c.close()
		w.Say(fmt.Sprintf("%s: Bluetooth disconnected", name))
		return map[string]any{"node": name, "state": stateClosed}, nil
	})
}

// open is the links that are up, or being brought up, as connections.
func (cs *connections) open(eng *engine.Engine) []session.Connection {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	var out []session.Connection
	for name, c := range cs.links {
		if c.eng != eng || !c.active() {
			continue
		}
		v := c.view()
		at, _ := v["address"].(string)
		out = append(out, session.Connection{Node: name, Over: "bluetooth", At: at, End: "bluetooth.disconnect",
			Attached: v["state"] == stateOpen || v["state"] == stateUpdating})
	}
	return out
}

// boards is every running node with Bluetooth to connect to, the link to
// each ("none" where the workbench has not connected), and what each can be
// asked for over it.
func (cs *connections) boards(eng *engine.Engine, only string) map[string]any {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	out := []map[string]any{}
	if eng != nil {
		for _, n := range eng.Nodes() {
			name := n.Spec().Name
			if (only != "" && name != only) || n.Firmware == nil {
				continue
			}
			if airOf(n) == nil {
				if why := unknownBluetooth(n); why != "" {
					out = append(out, map[string]any{"node": name, "state": stateUnknown, "why": why, "paired": false,
						"address": "", "companion": false, "update": "", "board": n.Spec().Firmware.Board})
				}
				continue
			}
			view := map[string]any{"node": name, "state": "none", "paired": false, "address": "", "why": ""}
			if c, ok := cs.links[name]; ok && c.eng == eng {
				view = c.view()
			}
			// What the board can be asked for over it: its companion, where
			// its build's name or its advert says it has one on Bluetooth, and
			// an update, where it boots through the bootloader that takes one.
			_, transport := n.Spec().Firmware.Companion()
			view["companion"] = transport == "ble" || airOf(n).OffersSerial()
			view["update"] = updateReadiness(n)
			view["board"] = n.Spec().Firmware.Board
			out = append(out, view)
		}
	}
	sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]["node"]) < fmt.Sprint(out[j]["node"]) })
	return map[string]any{"count": len(out), "connections": out}
}

// updateReadiness is whether a board takes an update over Bluetooth: "ready"
// where it booted through its bootloader, "bootloader" for an nRF52 board
// that booted without the one Resources can fetch for it, "unknown" for one
// whose bootloader nothing here fetches yet, and "" for a board that never
// will.
func updateReadiness(n *engine.Node) string {
	if _, nrf := airOf(n).(*ble.Air); !nrf {
		return ""
	}
	if b, ok := n.Firmware.Backend.(interface{ BootedThroughBootloader() bool }); ok && b.BootedThroughBootloader() {
		return "ready"
	}
	if !resource.KnowsBootloader(n.Spec().Firmware.Board) {
		return "unknown"
	}
	return "bootloader"
}

// unknownBluetooth is why a board whose build has Bluetooth cannot be
// connected to, or empty.
func unknownBluetooth(n *engine.Node) string {
	if b, ok := n.Firmware.Backend.(interface{ BluetoothUnknown() string }); ok {
		return b.BluetoothUnknown()
	}
	return ""
}

// airOf is the Bluetooth a running node's board offers, or nil.
func airOf(n *engine.Node) ble.Radio {
	if b, ok := n.Firmware.Backend.(interface{ BluetoothRadio() ble.Radio }); ok {
		return b.BluetoothRadio()
	}
	return nil
}

// pinField reads the PIN, which a person types as six digits and a script
// may send as a number. Absent means connect without pairing, which a board
// that wants none - or a look at its services - is content with.
func pinField(p any) (uint32, bool, error) {
	m, _ := p.(map[string]any)
	var n int
	switch v := m["pin"].(type) {
	case nil:
		return 0, false, nil
	case float64:
		n = int(v)
	case string:
		if v == "" {
			return 0, false, nil
		}
		var err error
		if n, err = strconv.Atoi(v); err != nil {
			return 0, false, fmt.Errorf("the PIN is six digits, not %q", v)
		}
	default:
		return 0, false, fmt.Errorf("the PIN is six digits")
	}
	if n < 0 || n > 999999 {
		return 0, false, fmt.Errorf("the PIN is six digits, at most 999999, not %d", n)
	}
	return uint32(n), true, nil
}
