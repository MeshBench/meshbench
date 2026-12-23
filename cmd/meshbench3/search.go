package main

import (
	"sort"
	"strings"
)

// ---- search ----

// Search answers in people's words: goals first, then places in the
// interface, then verbs, each saying where it lives so that next time it can
// be found without searching.
func (b *Bridge) Search(q string) []Hit {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return nil
	}
	words := strings.Fields(q)
	match := func(hay string, extra []string) (int, string) {
		hay = strings.ToLower(hay)
		best, why := 0, ""
		for _, e := range extra {
			if e == q {
				return 60, "you said \"" + e + "\""
			}
		}
		for _, e := range extra {
			if strings.Contains(e, q) || strings.Contains(q, e) {
				return 30, "you said \"" + e + "\""
			}
		}
		for _, w := range words {
			if strings.Contains(hay, w) {
				best += 4
				continue
			}
			hit := false
			for _, e := range extra {
				if strings.Contains(e, w) {
					best += 6
					why = "matches \"" + e + "\""
					hit = true
					break
				}
			}
			if !hit {
				return 0, ""
			}
		}
		return best, why
	}
	var hits []Hit
	for _, g := range goals {
		if s, why := match(g.Title+" "+g.Ask, g.Words); s > 0 {
			hits = append(hits, Hit{Kind: "goal", ID: g.ID, Title: g.Title, Where: "Start screen", Why: why, Score: s + 12})
		}
	}
	for _, m := range modes {
		for _, g := range m.Groups {
			for _, it := range g.Items {
				if s, why := match(it.Name+" "+it.Blurb, it.Words); s > 0 {
					hits = append(hits, Hit{Kind: "place", ID: it.ID, Title: it.Name, Where: m.Name + " › " + g.Name,
						Why: why, Score: s + 6, Mode: m.ID, Item: it.ID})
				}
			}
		}
	}
	for _, v := range b.verbs {
		if v.Internal {
			continue
		}
		if s, why := match(v.Name+" "+v.Title+" "+v.What, nil); s > 0 {
			head := strings.ToLower(v.Name + " " + v.Title)
			for _, w := range words {
				if strings.Contains(head, w) {
					s += 5
				}
			}
			if strings.Contains(v.Name, q) {
				s += 10
			}
			hits = append(hits, Hit{Kind: "verb", ID: v.Name, Title: v.Title, Where: v.Home, Why: why, Score: s})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > 40 {
		hits = hits[:40]
	}
	return hits
}
