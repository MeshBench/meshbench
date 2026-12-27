package fleet

import (
	"fmt"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
)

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
