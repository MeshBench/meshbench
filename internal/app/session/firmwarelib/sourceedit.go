package firmwarelib

import (
	"encoding/json"
	"os"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware/sources"
)

// registerSourceEdit: changing where a source is, what it is called, and
// whether its pre-releases count, for those that come with MeshBench as well.
func registerSourceEdit(st *state.Store, s *session.Sim) {
	st.Handle("firmware.source.edit", func(w *state.World, p any) (any, error) {
		id := session.PrimaryString(p, "source")
		if id == "" {
			return nil, session.BadParams("firmware.source.edit needs source: the id of the one to change")
		}
		was, src, err := changeSource(id, p)
		if err != nil {
			return nil, err
		}
		// What was read from another address says nothing about this one, and
		// the person has just said where to look.
		if src.Where() != was.Where() {
			_ = os.Remove(cachePath(id))
			delete(sourcesOf(s).failed, id)
			if src.Kind != sources.KindFolder {
				checkSources(st, s, w, []sources.Source{src})
			}
		}
		w.Say("changed the firmware source " + src.Name)
		return map[string]any{"id": src.ID, "name": src.Name, "kind": src.Kind, "changed": src.Changed}, nil
	})
}

// changeSource makes the change and answers the source before and after it.
func changeSource(id string, p any) (was, now sources.Source, err error) {
	store := sourceStore()
	all, err := store.List()
	if err != nil {
		return was, now, err
	}
	for _, x := range all {
		if x.ID == id {
			was = x
		}
	}
	if reset, _ := session.BoolField(p, "reset"); reset {
		now, err = store.Reset(id)
		return was, now, err
	}
	var e sources.Edit
	for name, to := range map[string]**string{"where": &e.Where, "name": &e.Name, "note": &e.Note} {
		if v, ok := session.NamedField(p, name); ok {
			*to = &v
		}
	}
	if on, ok := session.BoolOf(p, "pre"); ok {
		e.Pre = &on
	}
	if m, _ := p.(map[string]any); m["matches"] != nil {
		var ms []sources.Match
		b, _ := json.Marshal(m["matches"])
		if json.Unmarshal(b, &ms) != nil {
			return was, now, session.BadParams("matches is a list of {name, device}, with role and variant for a file that does not say")
		}
		e.Matches = &ms
	}
	now, err = store.Edit(id, e)
	return was, now, err
}
