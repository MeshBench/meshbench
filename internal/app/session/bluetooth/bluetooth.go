package bluetooth

import (
	"fmt"
	"sort"
	"strconv"
	"sync"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	ble "github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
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
		b, ok := n.Firmware.Backend.(interface{ BluetoothAir() *ble.Air })
		var air *ble.Air
		if ok {
			air = b.BluetoothAir()
		}
		if air == nil {
			return nil, fmt.Errorf("%s has no Bluetooth to connect to: it runs a build "+
				"without it, or a board whose Bluetooth is not modelled (the nRF52 "+
				"boards' is)", name)
		}
		conns.mu.Lock()
		if old, ok := conns.links[name]; ok && old.active() && old.eng == eng {
			conns.mu.Unlock()
			return nil, fmt.Errorf("%s is already connected, or connecting; "+
				"bluetooth.disconnect it first", name)
		}
		c := &connection{node: name, eng: eng, state: stateConnecting}
		conns.links[name] = c
		conns.mu.Unlock()
		go c.run(air, pin, havePIN, say)
		w.Say(fmt.Sprintf("%s: connecting over Bluetooth", name))
		return c.view(), nil
	})

	st.Handle("bluetooth.state", func(_ *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		conns.mu.Lock()
		defer conns.mu.Unlock()
		names := make([]string, 0, len(conns.links))
		for n := range conns.links {
			if name == "" || n == name {
				names = append(names, n)
			}
		}
		sort.Strings(names)
		out := make([]map[string]any, 0, len(names))
		for _, n := range names {
			out = append(out, conns.links[n].view())
		}
		return map[string]any{"count": len(out), "connections": out}, nil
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
