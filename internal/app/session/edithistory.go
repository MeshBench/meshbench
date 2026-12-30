package session

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// editsKept bounds how far back undo goes. Each step holds the network's
// nodes as they were, a few hundred kilobytes on a national one.
const editsKept = 50

// design is everything about an open network that undo puts back: what a
// person laid out, and none of what a run then did with it.
type design struct {
	nodes   []scenario.Node
	pins    []scenario.PinnedLink
	sends   []state.Send
	asserts []state.Assertion
}

// edit is one change to the design. renamed is set for a rename, which moves a
// node's stored settings with it rather than swapping one node for another.
type edit struct {
	what     string
	was, now design
	renamed  [2]string
}

// editHistory is what can be undone, newest last, and what was undone.
type editHistory struct {
	done, undone []edit
	// redraw draws the coverage on the map again.
	redraw func()
}

// editSays is what undoing a command is called, on the menu and in the status
// line. A command not here that changes the design is still undone.
var editSays = map[string]string{
	"nodes.place": "place a node", "nodes.duplicate": "duplicate", "nodes.move": "move",
	"nodes.delete": "remove", "nodes.delete_many": "remove", "nodes.keep": "trim the network",
	"nodes.undelete": "bring back nodes", "node.rename": "rename", "boundary.prune": "cut to the study area",
	"node.antenna": "antenna", "nodes.antenna": "antenna", "node.aim": "aim the antenna", "node.emitter": "interference", "node.noise": "noise floor",
	"node.set_board": "board", "node.set_firmware": "firmware", "node.set_firmware_only": "firmware", "firmware.set": "firmware",
	"nodes.regions": "regions", "infer.apply": "regions", "nodes.allow_flood": "flood permission",
	"radio.preset": "radio", "node.radio_adopt": "radio", "node.truerf": "reception model", "node.card": "SD card",
	"link.pin": "link strength", "link.unpin": "link strength", "import.commit": "import", "import.file": "import",
	"schedule.add": "scheduled send", "schedule.remove": "scheduled send", "schedule.clear": "schedule",
	"assert.add": "check", "assert.remove": "check",
}

func (s *Sim) design(w *state.World) design {
	return design{
		nodes:   append([]scenario.Node(nil), s.nodes...),
		pins:    append([]scenario.PinnedLink(nil), s.pinned...),
		sends:   append([]state.Send(nil), w.Sends...),
		asserts: append([]state.Assertion(nil), w.Assertions...),
	}
}

// noteEdit runs one command and keeps what it changed. Every command passes
// here, so one that edits the network is undoable without saying so itself.
func (s *Sim) noteEdit(w *state.World, verb string, params any, run func() (any, error)) (any, error) {
	if verb == "edit.undo" || verb == "edit.redo" {
		return run()
	}
	was, gen := s.design(w), s.designGen
	v, err := run()
	// Another network altogether is not a change to this one.
	if gen != s.designGen {
		return v, err
	}
	now := s.design(w)
	if err != nil || reflect.DeepEqual(was, now) {
		return v, err
	}
	// One node's coverage goes with the node: left on the map, it showed reach
	// from a place where nothing stands any more.
	// Changed, it is drawn again from where the node stands now.
	if c := w.Coverage; c != nil {
		before, after := named(was.nodes, c.Node), named(now.nodes, c.Node)
		switch {
		case before != nil && after == nil:
			w.Coverage = nil
		case before != nil && reachDiffers(*before, *after) && s.edits.redraw != nil:
			s.edits.redraw()
		}
	}
	what, ok := editSays[verb]
	if !ok {
		what = "the last change"
	}
	e := edit{what: what, was: was, now: now}
	if verb == "node.rename" {
		e.renamed[0], _ = stringField(params, "node")
		e.renamed[1] = nameAdded(was.nodes, now.nodes)
	}
	s.edits.done = append(s.edits.done, e)
	if len(s.edits.done) > editsKept {
		s.edits.done = s.edits.done[len(s.edits.done)-editsKept:]
	}
	s.edits.undone = nil
	s.sayEdits(w)
	return v, nil
}

func named(nodes []scenario.Node, name string) *scenario.Node {
	if i := slices.IndexFunc(nodes, func(n scenario.Node) bool { return n.Name == name }); i >= 0 {
		return &nodes[i]
	}
	return nil
}

// reachDiffers is whether anything that decides where a node is heard changed.
func reachDiffers(a, b scenario.Node) bool {
	return a.Position != b.Position || a.HeightAGLm != b.HeightAGLm || a.TxPowerDBm != b.TxPowerDBm ||
		!reflect.DeepEqual(a.Antenna, b.Antenna) || !reflect.DeepEqual(a.RxAntenna, b.RxAntenna)
}

// nameAdded is the node in now that was does not have.
func nameAdded(was, now []scenario.Node) string {
	had := map[string]bool{}
	for _, n := range was {
		had[n.Name] = true
	}
	for _, n := range now {
		if !had[n.Name] {
			return n.Name
		}
	}
	return ""
}

// forgetEdits is for another network opening: there is nothing in it to undo.
func (s *Sim) forgetEdits(w *state.World) {
	s.edits, s.designGen = editHistory{redraw: s.edits.redraw}, s.designGen+1
	s.sayEdits(w)
}

func (s *Sim) sayEdits(w *state.World) {
	last := func(es []edit) string {
		if len(es) == 0 {
			return ""
		}
		return es[len(es)-1].what
	}
	w.Undo, w.Redo = last(s.edits.done), last(s.edits.undone)
}

func registerEditHistory(st *state.Store, s *Sim) {
	s.edits.redraw = func() { go func() { _, _ = st.Do(context.Background(), "coverage.redraw", nil) }() }
	st.WrapCommands(s.noteEdit)

	step := func(from, to *[]edit, back bool) func(*state.World, any) (any, error) {
		verb, did := "redo", "Redone"
		if back {
			verb, did = "undo", "Undone"
		}
		return func(w *state.World, _ any) (any, error) {
			if len(*from) == 0 {
				return nil, control.WithCode(control.Conflict, fmt.Errorf("there is nothing to %s", verb))
			}
			e := (*from)[len(*from)-1]
			have, want, name, to2 := e.was, e.now, e.renamed[0], e.renamed[1]
			if back {
				have, want, name, to2 = e.now, e.was, e.renamed[1], e.renamed[0]
			}
			if err := s.putDesign(st, w, have, want, name, to2); err != nil {
				return nil, err
			}
			*from = (*from)[:len(*from)-1]
			*to = append(*to, e)
			s.sayEdits(w)
			w.Say(did + ": " + e.what)
			return map[string]any{"what": e.what, "nodes": len(s.nodes), "undo": w.Undo, "redo": w.Redo}, nil
		}
	}
	st.Handle("edit.undo", step(&s.edits.done, &s.edits.undone, true))
	st.Handle("edit.redo", step(&s.edits.undone, &s.edits.done, false))
}

// putDesign makes want the network, changing no more than differs: a node
// moved back stays running, where a change to what is in the network starts
// its firmware again, as making it did.
func (s *Sim) putDesign(st *state.Store, w *state.World, have, want design, from, to string) error {
	w.Sends, w.Assertions = want.sends, want.asserts
	if from != "" && to != "" {
		s.rename(st, w, from, to)
		return nil
	}
	if !reflect.DeepEqual(have.pins, want.pins) {
		if err := s.setPins(st, w, want.pins); err != nil {
			return err
		}
	}
	if reflect.DeepEqual(have.nodes, want.nodes) {
		return nil
	}
	if s.putInPlace(w, have.nodes, want.nodes) {
		w.Links = nil
		s.warm(st, len(s.nodes))
		return nil
	}
	s.relay(st, w, append([]scenario.Node(nil), want.nodes...))
	return nil
}

// putInPlace puts back positions and regions without a rebuild, and answers
// false when anything else differs.
func (s *Sim) putInPlace(w *state.World, have, want []scenario.Node) bool {
	if len(have) != len(want) || len(w.Nodes) != len(want) {
		return false
	}
	for i := range want {
		a, b := have[i], want[i]
		a.Position.Lat, a.Position.Lon = b.Position.Lat, b.Position.Lon
		a.Regions, a.AllowAnyFlood = b.Regions, b.AllowAnyFlood
		if !reflect.DeepEqual(a, b) || w.Nodes[i].Name != b.Name {
			return false
		}
	}
	for i := range want {
		if have[i].Position != want[i].Position {
			s.MoveNode(w, i, want[i].Position.Lat, want[i].Position.Lon)
		}
		s.nodes[i].AllowAnyFlood = want[i].AllowAnyFlood
		if !reflect.DeepEqual(have[i].Regions, want[i].Regions) {
			s.nodes[i].Regions = want[i].Regions
			w.Nodes[i].Regions = append([]string(nil), want[i].Regions...)
			s.ApplyRegionsLive(want[i].Name, have[i].Regions, s.nodes[i])
		}
	}
	return true
}
