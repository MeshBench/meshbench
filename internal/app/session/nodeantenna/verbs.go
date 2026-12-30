package nodeantenna

import (
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/geo"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func registerNodeAntenna(st *state.Store, s *session.Sim) {
	registerRead(st, s)
	registerSet(st, s)
	registerAim(st, s)
	registerEmitter(st, s)
	registerNoise(st, s)
}

func registerRead(st *state.Store, s *session.Sim) {
	st.Handle("node.antenna", func(_ *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, session.BadParams("node.antenna needs a node")
		}
		i, ok := s.NodeIndex(name)
		if !ok {
			return nil, session.NoSuchNode(name)
		}
		receive, _ := session.BoolOf(p, "receive")
		return describeEnd(s.Nodes()[i], receive), nil
	})
}

// registerSet is the one verb that changes an antenna, for one node or for as
// many as the filters leave.
//
// One verb rather than a per-node and a fleet-wide pair, because "every node"
// and "this node" differ only in a filter and two verbs would have to be kept
// agreeing about what a partial change means. It follows nodes.regions, which
// is the same shape for the same reason.
func registerSet(st *state.Store, s *session.Sim) {
	st.Handle("nodes.antenna", func(w *state.World, p any) (any, error) {
		which, err := session.NamedNodes(s, "nodes.antenna", p)
		if err != nil {
			return nil, err
		}
		kind, _ := session.NamedField(p, "kind")
		nodes := append([]scenario.Node(nil), s.Nodes()...)
		receive, _ := session.BoolOf(p, "receive")
		separate, told := session.BoolOf(p, "separate")
		if receive && told && !separate {
			return nil, session.BadParams("nodes.antenna: receive changes the antenna separate false takes away")
		}
		var last scenario.Node
		changed := 0
		for i := range nodes {
			if which != nil && !which[nodes[i].Name] {
				continue
			}
			if kind != "" && string(nodes[i].Kind) != kind {
				continue
			}
			if err := change(&nodes[i], p, receive, told, separate); err != nil {
				return nil, session.BadParams("nodes.antenna: %v", err)
			}
			nodes[i].HeightAGLm, err = session.NamedNumInRange(
				"nodes.antenna", "height_m", p, nodes[i].HeightAGLm, 0, session.MaxHeightM)
			if err != nil {
				return nil, err
			}
			last, changed = nodes[i], changed+1
		}
		if changed == 0 {
			return nil, fmt.Errorf(
				"no node is of kind %q, so there is nothing to put an antenna on", kind)
		}
		commit(st, s, w, nodes)
		w.Say(said(changed, last, receive))
		out := describeEnd(last, receive)
		delete(out, "node")
		delete(out, "peak_dbi")
		out["nodes"] = changed
		return out, nil
	})
}

// change applies the call to one node: to the antenna it sends on, or to the
// one it listens on.
func change(n *scenario.Node, p any, receive, saidSeparate, separate bool) error {
	switch {
	case saidSeparate && !separate:
		n.RxAntenna = nil
	case n.RxAntenna == nil && (receive || separate):
		// It starts as a copy, so nothing changes until something is said.
		m := n.Antenna
		n.RxAntenna = &m
	}
	if receive {
		m, err := overlay(*n.RxAntenna, p)
		if err != nil {
			return err
		}
		n.RxAntenna = &m
		return nil
	}
	m, err := overlay(n.Antenna, p)
	if err != nil {
		return err
	}
	n.Antenna = m
	return nil
}

// registerAim turns a node's antenna towards another one.
//
// Bearing is a spatial quantity, and the question is almost never "what is the
// number": it is "point this at the mast on that hill". The arithmetic is two
// positions the scenario already holds, so making somebody read a bearing off a
// map and type it back is asking them to do a job the tool can do exactly.
func registerAim(st *state.Store, s *session.Sim) {
	st.Handle("node.aim", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		at, _ := session.NamedField(p, "at")
		if name == "" || at == "" {
			return nil, session.BadParams("node.aim needs a node and an at")
		}
		from, ok := s.NodeIndex(name)
		if !ok {
			return nil, session.NoSuchNode(name)
		}
		to, ok := s.NodeIndex(at)
		if !ok {
			return nil, session.NoSuchNode(at)
		}
		if from == to {
			return nil, session.BadParams("%s cannot be aimed at itself", name)
		}
		a, b := s.Nodes()[from].Position, s.Nodes()[to].Position
		if a == b {
			// Two nodes at one point have no direction between them, and turning
			// an antenna to an arbitrary bearing would look like an answer.
			return nil, fmt.Errorf(
				"%s and %s are at the same position, so there is no bearing between them",
				name, at)
		}
		bearing := compass(geo.BearingDeg(a.Lat, a.Lon, b.Lat, b.Lon))
		nodes := append([]scenario.Node(nil), s.Nodes()...)
		turned := nodes[from].Antenna
		if receive, _ := session.BoolOf(p, "receive"); receive {
			if nodes[from].RxAntenna == nil {
				return nil, fmt.Errorf("%s listens on the antenna it sends on; give it a separate one first, with nodes.antenna", name)
			}
			turned = *nodes[from].RxAntenna
			turned.BearingDeg = bearing
			nodes[from].RxAntenna = &turned
		} else {
			turned.BearingDeg = bearing
			nodes[from].Antenna = turned
		}
		commit(st, s, w, nodes)
		// What it won, not just where it points: on an omni the answer is "the
		// same as before", and a control that reports success while changing
		// nothing is one somebody trusts once.
		gain := turned.GainAlongDBi(bearing)
		w.Say(fmt.Sprintf("%s points at %s, %.0f degrees, %.1f dBi that way",
			name, at, bearing, gain))
		return map[string]any{
			"node": name, "at": at, "bearing_deg": bearing,
			"distance_km": geo.DistanceKm(a.Lat, a.Lon, b.Lat, b.Lon),
			"gain_dbi":    gain,
		}, nil
	})
}

// commit rebuilds the engine over the changed nodes and re-warms the links.
//
// An antenna is physics, not a label: the engine caches each pair's look angles
// and gains, and it holds its own copy of every node's spec. Mutating the
// scenario in place would leave both answering about the antenna that used to
// be there, which is precisely the failure that makes an aiming control look
// like it does nothing.
func commit(st *state.Store, s *session.Sim, w *state.World, nodes []scenario.Node) {
	s.BuildSeeded(nodes, s.FreqMHz(), s.Seed())
	session.Relist(w, nodes)
	w.Links = nil
	s.Warm(st, len(nodes))
}

// said is the sentence the interface prints, naming the node when there is one
// to name and counting them when there is not.
func said(changed int, last scenario.Node, receive bool) string {
	end := describeEnd(last, receive)
	shape, _ := end["pattern"].(string)
	what := strings.TrimSpace(fmt.Sprintf("%s, %g m up", shape, last.HeightAGLm))
	if shape == "yagi" {
		what += fmt.Sprintf(", pointing to %.0f degrees", end["bearing_deg"])
	}
	if receive {
		what += ", to listen on"
	}
	if changed == 1 {
		return last.Name + ": " + what
	}
	return fmt.Sprintf("%d nodes now carry a %s", changed, what)
}
