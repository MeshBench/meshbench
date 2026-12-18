package main

import (
	"context"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// Whether a verb is the session's own callback is the session's to say. A
// guess from the name refused real verbs - setting the study area, a build
// for every node, the boot settings, reading a link's analysis back - with
// "the session's own callback", from buttons that showed nothing else.
func TestEveryPublicVerbCanBeCalledFromTheWindow(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := NewField(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}, "off")
	defer b.closeAll()
	if r := b.New(); !r.OK {
		t.Fatal(r.Said)
	}
	pub := b.cur().st.PublicVerbs()
	for _, name := range pub {
		v := b.byName[name]
		if v == nil {
			continue
		}
		if v.Internal {
			t.Errorf("%s is public in the session but refused by the window", name)
		}
	}
	if r := b.Do("boundary.set", map[string]string{"query": "Fife"}); strings.Contains(r.Said, "own callback") {
		t.Errorf("boundary.set: %s", r.Said)
	}
}
