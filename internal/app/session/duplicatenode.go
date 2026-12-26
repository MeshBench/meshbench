package session

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// copyStepM is how far a copy stands from the node it was made of: close
// enough to share its hill, far enough to be picked up apart from it.
const copyStepM = 150

const metresPerDegree = 111_320

func registerDuplicateNode(st *state.Store, s *Sim) {
	st.Handle("nodes.duplicate", func(w *state.World, p any) (any, error) {
		names, err := namesOf("nodes.duplicate", p)
		if err != nil {
			return nil, err
		}
		if len(names) == 0 {
			return nil, badParams("nodes.duplicate needs at least one node to copy")
		}
		if err := UnknownNames("nodes.duplicate", w.Nodes, names); err != nil {
			return nil, err
		}
		nodes, made := append([]scenario.Node(nil), s.nodes...), []string{}
		for _, name := range names {
			i, _ := s.NodeIndex(name)
			c := copyOf(nodes[i], nodes)
			nodes, made = append(nodes, c), append(made, c.Name)
		}
		s.relay(st, w, nodes)
		// The copies are what is moved or changed next, so they are picked.
		for i := range w.Nodes {
			w.Nodes[i].Selected = i >= len(nodes)-len(made)
		}
		w.Say("made " + strings.Join(namedFew(made), ", "))
		return map[string]any{"made": made, "nodes": len(nodes)}, nil
	})
}

// copyOf is a node like n beside it, with a name of its own. It is another
// device: the real node's key and what was observed of it stay with the
// original, and its firmware makes an identity at its first boot.
func copyOf(n scenario.Node, all []scenario.Node) scenario.Node {
	n.Name = copyName(n.Name, all)
	n.PublicKey, n.FloodMaxSeen, n.CardFile = "", 0, ""
	n.Regions = append([]string(nil), n.Regions...)
	lat, lon := n.Position.Lat, n.Position.Lon
	n.Position.Lon = toMetre(lon + copyStepM/(metresPerDegree*math.Cos(lat*math.Pi/180)))
	n.Position.Lat = toMetre(lat - copyStepM/metresPerDegree)
	return n
}

var numbered = regexp.MustCompile(`^(.*\S) (\d+)$`)

// copyName is the next free name in the line: Repeater, Repeater 2, Repeater 3.
func copyName(name string, all []scenario.Node) string {
	have := map[string]bool{}
	for _, n := range all {
		have[strings.ToLower(n.Name)] = true
	}
	base, at := name, 2
	if m := numbered.FindStringSubmatch(name); m != nil {
		if k, err := strconv.Atoi(m[2]); err == nil {
			base, at = m[1], k+1
		}
	}
	for have[strings.ToLower(fmt.Sprintf("%s %d", base, at))] {
		at++
	}
	return fmt.Sprintf("%s %d", base, at)
}

// toMetre is a coordinate to five decimals, about a metre: a place worked out
// says no more than one somebody typed.
func toMetre(deg float64) float64 { return math.Round(deg*1e5) / 1e5 }
