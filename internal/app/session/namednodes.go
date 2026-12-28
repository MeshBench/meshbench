package session

// NamedNodes is which nodes a change is for: one under `node`, several under
// `nodes`, or nil for every one.
//
// A name nothing holds is refused. It was read as no name at all, and a call
// meant for two repeaters changed the regions of the whole network.
func NamedNodes(s *Sim, verb string, p any) (map[string]bool, error) {
	var names []string
	one, _ := stringField(p, "node")
	if one != "" {
		names = append(names, one)
	}
	if m, ok := p.(map[string]any); ok && m["nodes"] != nil {
		many, err := NamesOf(verb, m["nodes"])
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
			return nil, noSuchNode(n)
		}
		out[n] = true
	}
	return out, nil
}
