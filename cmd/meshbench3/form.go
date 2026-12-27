package main

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
)

// ---- autofill ----

var regionsList = []Suggestion{{"#sco", "Scotland", "baseline"}, {"#ioi", "Isle of Ireland", "baseline"},
	{"#wls", "Wales", "baseline"}, {"#eng-ne", "North East England", "peer"}, {"*", "Everything", "wildcard"}}
var tickRE = regexp.MustCompile("`([^`]{1,24})`")

// nodeParam is whether a verb's parameter names a node. The clock's `at` is a
// date, and the antenna's is another node.
func nodeParam(verb, n string) bool {
	if verb == "sim.clock" {
		return false
	}
	switch n {
	case "node", "a", "b", "to", "from", "names", "nodes", "senders", "aim_at", "target", "at":
		return true
	}
	return false
}

// Form returns every field of a verb, filled from the selection, the current
// state or the documented example, each saying where its value came from,
// with the choices that make sense for it.
func (b *Bridge) Form(verb string, ctx Context) []Field {
	v := b.byName[verb]
	if v == nil {
		return nil
	}
	out := []Field{}
	nodeSlot := 0
	for _, p := range v.Params {
		f := Field{Param: p}
		switch {
		case nodeParam(verb, p.Name):
			if nodeSlot < len(ctx.Selected) {
				if p.Type == "array" {
					f.Value, f.Source = strings.Join(ctx.Selected, ", "), "your selection"
				} else {
					f.Value, f.Source = ctx.Selected[nodeSlot], "your selection"
				}
				nodeSlot++
			}
		case p.Name == "url" || (p.Name == "source" && strings.Contains(p.What, "URL")):
			f.Value, f.Source = "https://corescope.scotmesh.net", "remembered"
		}
		f.Options = b.Suggest(verb, p.Name, "", ctx)
		// The manual's example names nodes of the network it was written
		// on; offered as a node here it was a name this network has not got,
		// and Run was refused. A node field takes one only if it is here.
		if f.Value == "" && p.Required {
			if ex, ok := v.Example[p.Name]; ok && (!nodeParam(verb, p.Name) || offered(f.Options, fmtVal(ex))) {
				f.Value, f.Source = fmtVal(ex), "example"
			}
		}
		out = append(out, f)
	}
	return out
}

func offered(opts []Suggestion, v string) bool {
	for _, o := range opts {
		if o.Value == v {
			return true
		}
	}
	return false
}

func fmtVal(x any) string {
	switch t := x.(type) {
	case string:
		return t
	case []any:
		s := make([]string, len(t))
		for i, e := range t {
			s[i] = fmtVal(e)
		}
		return strings.Join(s, ", ")
	case float64:
		if t == math.Trunc(t) {
			return fmt.Sprint(int64(t))
		}
		return fmt.Sprint(t)
	default:
		bs, _ := json.Marshal(t)
		return string(bs)
	}
}

// Suggest lists what a field could hold, best first, narrowed by what has
// been typed. Node names and builds come from the session, not a list.
func (b *Bridge) Suggest(verb, param, typed string, ctx Context) []Suggestion {
	v := b.byName[verb]
	var p *Param
	if v != nil {
		for i := range v.Params {
			if v.Params[i].Name == param {
				p = &v.Params[i]
			}
		}
	}
	s := b.snap()
	var all []Suggestion
	add := func(x ...Suggestion) { all = append(all, x...) }
	switch {
	case nodeParam(verb, param):
		for _, n := range ctx.Selected {
			add(Suggestion{n, n, "selected"})
		}
		if s != nil {
			for _, n := range s.Nodes {
				add(Suggestion{n.Name, n.Name, kindWord(n.Kind)})
			}
		}
	case param == "version" || param == "build" || (param == "source" && strings.Contains(verb, "firmware")):
		if s != nil {
			for _, r := range s.Library {
				j, _ := json.Marshal(r)
				var m map[string]any
				_ = json.Unmarshal(j, &m)
				name := fmt.Sprint(firstOf(m, "Version", "Name", "Ref"))
				add(Suggestion{name, name, "in your library"})
			}
		}
	case param == "board":
		if s != nil {
			for _, r := range s.BoardMatrix {
				j, _ := json.Marshal(r)
				var m map[string]any
				_ = json.Unmarshal(j, &m)
				name := fmt.Sprint(firstOf(m, "Board", "Name"))
				add(Suggestion{name, name, "board profile"})
			}
		}
	case param == "role":
		add(Suggestion{"simple_repeater", "Repeater", ""}, Suggestion{"companion_radio", "Companion", ""},
			Suggestion{"simple_room_server", "Room server", ""})
	case param == "scope" || param == "regions" || param == "region":
		add(regionsList...)
	case param == "url" || param == "source":
		add(Suggestion{"https://corescope.scotmesh.net", "ScotMesh CoreScope", "remembered"})
	case p != nil && p.Type == "bool":
		add(Suggestion{"true", "Yes", ""}, Suggestion{"false", "No", ""})
	}
	if p != nil {
		for _, m := range tickRE.FindAllStringSubmatch(p.What, -1) {
			w := m[1]
			if !strings.ContainsAny(w, " =(") {
				add(Suggestion{w, w, "from the verb's own description"})
			}
		}
	}
	// A node from the manual's example is not a node of this network.
	if v != nil && !nodeParam(verb, param) {
		if ex, ok := v.Example[param]; ok {
			add(Suggestion{fmtVal(ex), fmtVal(ex), "example"})
		}
	}
	seen := map[string]bool{}
	out := []Suggestion{}
	t := strings.ToLower(typed)
	for _, x := range all {
		if x.Value == "" || x.Value == "<nil>" || seen[x.Value] ||
			(t != "" && !strings.Contains(strings.ToLower(x.Label+" "+x.Value), t)) {
			continue
		}
		seen[x.Value] = true
		out = append(out, x)
		if len(out) >= 40 {
			break
		}
	}
	return out
}

func firstOf(m map[string]any, keys ...string) any {
	for _, k := range keys {
		if x, ok := m[k]; ok && fmt.Sprint(x) != "" {
			return x
		}
	}
	return ""
}

func kindWord(k string) string {
	return map[string]string{"simple-repeater": "repeater", "advanced-repeater": "advanced repeater",
		"companion": "companion", "room-server": "room server", "sdr-observer": "observer", "emitter": "emitter"}[k]
}
