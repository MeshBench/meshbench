package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// A network opened by its path is spoken of by its name, not by where it is.
func TestANetworkIsCalledByItsNameNotItsPath(t *testing.T) {
	for project, want := range map[string]string{
		"/home/somebody/nets/hill-country.json": "hill-country",
		"fixture-lakes":                         "lakes",
		"":                                      "this network",
	} {
		b := &Bridge{}
		b.view.Project = project
		if got := b.networkName(); got != want {
			t.Errorf("%q is called %q, want %q", project, got, want)
		}
	}
}

// A script that opened another network left the window calling it by the last
// one's name, and saving wrote it over that one without a question.
func TestANetworkOpenedByAScriptIsNotSavedOverTheLast(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := NewField(ctx, func() (*state.Store, *session.Sim) {
		return session.Boot(session.Options{Headless: true, NoPrefs: true})
	}, "off")
	defer b.closeAll()
	mine := filepath.Join(t.TempDir(), "mine.json")
	if r := b.New(); !r.OK {
		t.Fatal(r.Said)
	}
	if r := b.Do("nodes.place", map[string]string{"name": "Hilltop", "lat": "56", "lon": "-3"}); !r.OK {
		t.Fatal(r.Said)
	}
	if r := b.SaveTo(mine); !r.OK {
		t.Fatal(r.Said)
	}
	other := filepath.Join(t.TempDir(), "other.json")
	if r := b.SaveTo(other); !r.OK {
		t.Fatal(r.Said)
	}
	if r := b.Open(mine); !r.OK {
		t.Fatal(r.Said)
	}
	b.refresh(true)
	if b.name != "mine" {
		t.Fatalf("opened as %q", b.name)
	}
	if _, err := b.cur().st.Do(ctx, "project.open", other); err != nil {
		t.Fatal(err)
	}
	b.refresh(true)
	if r := b.Save(""); r.OK || len(r.Missing) == 0 {
		t.Errorf("saved without asking for a name: %+v", r)
	}
}
