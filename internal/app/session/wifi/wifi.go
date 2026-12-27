package wifi

import (
	"fmt"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

func registerWiFi(st *state.Store, s *session.Sim) {
	s.AddConnections(func() []session.Connection { return onNetwork(s.LiveEngine()) })
	st.Handle("wifi.state", func(_ *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		return boards(s.LiveEngine(), name), nil
	})
}

// boards is every running node whose board's Wi-Fi the workbench reaches,
// and what each is doing.
func boards(eng *engine.Engine, only string) map[string]any {
	out := []map[string]any{}
	if eng != nil {
		for _, n := range eng.Nodes() {
			name := n.Spec().Name
			if (only != "" && name != only) || n.Firmware == nil {
				continue
			}
			b, ok := n.Firmware.Backend.(interface {
				WiFiState() (emulated.WiFiState, bool)
			})
			if !ok {
				continue
			}
			w, has := b.WiFiState()
			if !has {
				continue
			}
			out = append(out, view(name, w))
		}
	}
	sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]["node"]) < fmt.Sprint(out[j]["node"]) })
	return map[string]any{"count": len(out), "boards": out}
}

// onNetwork is every board on Wi-Fi - its own access point, or the bench's
// network - as connections.
func onNetwork(eng *engine.Engine) []session.Connection {
	list, _ := boards(eng, "")["boards"].([]map[string]any)
	var out []session.Connection
	for _, b := range list {
		c := session.Connection{Node: fmt.Sprint(b["node"]), Over: "wifi"}
		switch b["state"] {
		case "access_point":
			c.At, c.Attached = fmt.Sprint(b["access_point"]), true
		case "joined":
			c.At, c.Attached = fmt.Sprint(b["network"]), true
		case "joining":
			c.At = fmt.Sprint(b["network"])
		default:
			continue
		}
		out = append(out, c)
	}
	return out
}

// view is one board's Wi-Fi in the words the window shows: its own access
// point and page, or the bench's network and its companion.
func view(name string, w emulated.WiFiState) map[string]any {
	state := "off"
	switch {
	case w.Missing:
		state = "missing"
	case w.Page != "":
		state = "access_point"
	case w.Joined:
		state = "joined"
	case w.Why != "":
		state = "refused"
	case w.Network != "":
		state = "joining"
	}
	return map[string]any{
		"node": name, "state": state,
		"access_point": w.AccessPoint, "page": w.Page,
		"network": w.Network, "companion": w.Companion, "web": w.Web,
		"access": w.Access, "this_computer": w.ThisComputer, "why": w.Why,
	}
}
