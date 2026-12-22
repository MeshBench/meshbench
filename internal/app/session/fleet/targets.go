package fleet

import (
	"fmt"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// namedNodes is which nodes a change is for: one under `node`, several under
// `nodes`, or nil for every one.
//
// A name nothing holds is refused. It was read as no name at all, and a call
// meant for two repeaters changed the regions of the whole network.
func namedNodes(s *session.Sim, verb string, p any) (map[string]bool, error) {
	var names []string
	one, _ := session.StringField(p, "node")
	if one != "" {
		names = append(names, one)
	}
	if m, ok := p.(map[string]any); ok && m["nodes"] != nil {
		many, err := session.NamesOf(verb, m["nodes"])
		if err != nil {
			return nil, err
		}
		names = append(names, many...)
	}
	if len(names) == 0 {
		return nil, nil
	}
	out := map[string]bool{}
	for _, n := range names {
		if _, ok := s.NodeIndex(n); !ok {
			return nil, session.NoSuchNode(n)
		}
		out[n] = true
	}
	return out, nil
}

// nobodyToSendTo is why a fleet command had no target: a node or a kind the
// network has not got, or nodes it has that are not running. All three read as
// "no node is running firmware", over a mesh with fifty-six of them up.
func nobodyToSendTo(s *session.Sim, only, kind string) error {
	if only != "" {
		if _, ok := s.NodeIndex(only); !ok {
			return session.NoSuchNode(only)
		}
		return fmt.Errorf("%s is not running firmware, so there is nothing to send to", only)
	}
	if kind != "" {
		have := map[string]bool{}
		for _, n := range s.Nodes() {
			have[string(n.Kind)] = true
		}
		if !have[kind] {
			list := make([]string, 0, len(have))
			for k := range have {
				list = append(list, k)
			}
			sort.Strings(list)
			return session.BadParams("no node here is a %q; this network has %s", kind, strings.Join(list, ", "))
		}
		return fmt.Errorf("no %s is running firmware, so there is nothing to send to", kind)
	}
	return fmt.Errorf("no node is running firmware, so there is nothing to send to")
}
