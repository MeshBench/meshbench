package study

import (
	"fmt"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// weakPoint is one repeater and what is lost with it.
type weakPoint struct {
	Node   string   `json:"node"`
	CutOff []string `json:"cut_off"`
}

func registerWeakPoints(st *state.Store, s *session.Sim) {
	st.Handle("plan.weak_points", func(w *state.World, _ any) (any, error) {
		nodes := s.Nodes()
		if len(infrastructure(nodes)) == 0 {
			return nil, fmt.Errorf("no repeaters in this network, so nothing passes messages on")
		}
		if s.Warming() {
			return nil, fmt.Errorf("the links are still being measured; try again once they are")
		}
		m := meshOf(nodes, w.Links)
		weak, spare := m.weakPoints()
		alone := m.names(m.outside(m.groups(-1), nil))
		if len(weak) == 0 {
			w.Say("no single repeater cuts any node off")
		} else {
			w.Say(fmt.Sprintf("%s matters most: without it %d nodes are cut off", weak[0].Node, len(weak[0].CutOff)))
		}
		return map[string]any{"weak": weak, "spare": spare, "alone": alone}, nil
	})
}

// mesh is who can hear whom, both ways, and who passes messages on.
type mesh struct {
	nodes  []scenario.Node
	relays []bool
	talks  []bool // it holds a conversation: a listener or an emitter does not
	near   [][]int
}

// meshOf keeps the links that close in both directions: one that works one way
// carries no message that has to be answered.
func meshOf(nodes []scenario.Node, links []state.Link) mesh {
	m := mesh{nodes: nodes, relays: make([]bool, len(nodes)), talks: make([]bool, len(nodes)), near: make([][]int, len(nodes))}
	for i, n := range nodes {
		m.relays[i] = n.Kind == scenario.SimpleRepeater || n.Kind == scenario.AdvancedRepeater
		m.talks[i] = n.Kind != scenario.SDRObserver && n.Kind != scenario.Emitter
	}
	for _, l := range links {
		if l.Known && l.MarginDB > 0 && l.A < len(nodes) && l.B < len(nodes) {
			m.near[l.A], m.near[l.B] = append(m.near[l.A], l.B), append(m.near[l.B], l.A)
		}
	}
	return m
}

// groups are the nodes that can reach each other through repeaters with one
// left out, or none for -1. A companion belongs with every repeater it hears
// and joins none of them together, because it passes nothing on.
func (m mesh) groups(without int) [][]int {
	seen := make([]bool, len(m.nodes))
	var out [][]int
	for i := range m.nodes {
		if !m.relays[i] || seen[i] || i == without {
			continue
		}
		in, queue := map[int]bool{i: true}, []int{i}
		seen[i] = true
		for len(queue) > 0 {
			at := queue[0]
			queue = queue[1:]
			for _, b := range m.near[at] {
				if b == without || in[b] || !m.talks[b] {
					continue
				}
				in[b] = true
				if m.relays[b] {
					seen[b] = true
					queue = append(queue, b)
				}
			}
		}
		group := make([]int, 0, len(in))
		for k := range in {
			group = append(group, k)
		}
		out = append(out, group)
	}
	return out
}

// outside is every node that is not in the largest group. Those in already
// never could reach the rest, so they add nothing to a group's size.
func (m mesh) outside(groups [][]int, already map[int]bool) []int {
	var most []int
	size := 0
	for _, g := range groups {
		n := 0
		for _, i := range g {
			if !already[i] {
				n++
			}
		}
		if n > size {
			most, size = g, n
		}
	}
	in := map[int]bool{}
	for _, i := range most {
		in[i] = true
	}
	var out []int
	for i := range m.nodes {
		if m.talks[i] && !in[i] {
			out = append(out, i)
		}
	}
	return out
}

// weakPoints is every repeater whose loss cuts somebody else off from the
// largest part of the network, worst first, and how many can be lost freely.
func (m mesh) weakPoints() ([]weakPoint, int) {
	already := map[int]bool{}
	for _, i := range m.outside(m.groups(-1), nil) {
		already[i] = true
	}
	weak, spare := []weakPoint{}, 0
	for i := range m.nodes {
		if !m.relays[i] || already[i] {
			continue
		}
		var lost []int
		for _, k := range m.outside(m.groups(i), already) {
			if k != i && !already[k] {
				lost = append(lost, k)
			}
		}
		if len(lost) == 0 {
			spare++
			continue
		}
		weak = append(weak, weakPoint{Node: m.nodes[i].Name, CutOff: m.names(lost)})
	}
	sort.SliceStable(weak, func(a, b int) bool { return len(weak[a].CutOff) > len(weak[b].CutOff) })
	return weak, spare
}

func (m mesh) names(at []int) []string {
	out := make([]string, 0, len(at))
	for _, i := range at {
		out = append(out, m.nodes[i].Name)
	}
	return out
}
