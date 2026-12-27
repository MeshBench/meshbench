package session

import (
	"sort"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// Connection is one way something reaches a node: an app, a phone, a
// computer's own port, or MeshBench itself.
type Connection struct {
	Node string `json:"node"`
	// Over is tcp, serial, usb, phone, bluetooth, wifi or meshbench.
	Over string `json:"over"`
	// Attached is whether anything is at the other end now, rather than being
	// waited for.
	Attached bool `json:"attached"`
	// At is where it is: an address, a port's name, a network's name.
	At string `json:"at"`
	// End is the command that ends it, given the node; empty where only the
	// firmware can.
	End string `json:"end,omitempty"`
}

// ConnectionSource is one domain's connections. It runs on the store's
// goroutine.
type ConnectionSource func() []Connection

// AddConnections registers a source. Called by a domain as it registers.
func (s *Sim) AddConnections(src ConnectionSource) {
	s.connectionSources = append(s.connectionSources, src)
}

func registerConnectList(st *state.Store, s *Sim) {
	st.Handle("connect.list", func(w *state.World, _ any) (any, error) {
		out := []Connection{}
		for _, ep := range s.endpoints() {
			out = append(out, served(ep, s.usbPortOf(ep.Node)))
		}
		for _, c := range w.Companions {
			if c.Connected {
				out = append(out, Connection{Node: c.Node, Over: "meshbench", Attached: true, End: "companion.disconnect"})
			}
		}
		for _, src := range s.connectionSources {
			out = append(out, src()...)
		}
		sort.SliceStable(out, func(i, j int) bool { return out[i].Node < out[j].Node })
		return map[string]any{"count": len(out), "connections": out}, nil
	})
}

// served is one endpoint as a connection. port is what the computer called
// the node's USB, once it has.
func served(ep state.Endpoint, port string) Connection {
	c := Connection{Node: ep.Node, Over: ep.Kind, Attached: ep.Attached, At: ep.Addr, End: "bench.drop"}
	switch ep.Kind {
	case "ble":
		c.Over = "phone"
	case "usb":
		c.At = port
	}
	return c
}
