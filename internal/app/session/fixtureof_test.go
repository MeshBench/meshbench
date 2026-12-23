package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Save wrote the nodes alone, so the messages planned, the checks, the study
// area, the seed and the calibration were gone when the file was next opened.
func TestASavedStudyOpensAsItWas(t *testing.T) {
	st := state.New(10)
	s := &Sim{}
	Register(st, s)
	done := make(chan any, 1)
	st.HandleInternal("test.fixture", func(w *state.World, _ any) (any, error) {
		done <- s.FixtureOf(w, "again")
		return nil, nil
	})
	go st.Run(t.Context())
	do := func(verb string, p any) {
		t.Helper()
		if _, err := st.Do(t.Context(), verb, p); err != nil {
			t.Fatalf("%s: %v", verb, err)
		}
	}
	first := filepath.Join(t.TempDir(), "first.json")
	write := func(path string, v any) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(first, map[string]any{
		"nodes": []scenario.Node{repeaterNode("Alpha"), repeaterNode("Bravo")},
		"seed":  77, "freq_mhz": 868.5, "excess_loss_db": 18.5, "margin_km": 12,
		"links": []scenario.PinnedLink{{A: "Alpha", B: "Bravo", LossDB: 120}},
		"areas": []map[string]any{{"name": "Somewhere", "boundaries": []scenario.Boundary{{
			Name:  "Somewhere",
			Rings: []scenario.Ring{{{Lat: 1, Lon: 1}, {Lat: 1, Lon: 2}, {Lat: 2, Lon: 2}}},
			Holes: []scenario.Ring{{{Lat: 1.2, Lon: 1.2}, {Lat: 1.2, Lon: 1.4}, {Lat: 1.4, Lon: 1.4}}},
		}}}},
	})
	do("project.open", first)
	do("schedule.add", map[string]any{"node": "Alpha", "at_ms": 5000.0, "every_ms": 9000.0, "command": "advert"})
	do("assert.add", map[string]any{"kind": "delivered", "at_least": 1.0})

	saved := func() Loaded {
		t.Helper()
		path := filepath.Join(t.TempDir(), "again.json")
		do("test.fixture", nil)
		write(path, <-done)
		l, err := LoadFixture(path)
		if err != nil {
			t.Fatal(err)
		}
		do("project.open", path)
		return l
	}
	once := saved()
	if once.seed != 77 || once.freqMHz != 868.5 || once.excessDB == nil || *once.excessDB != 18.5 || once.margin != 12 {
		t.Errorf("seed %d, %v MHz, calibration %v, margin %v", once.seed, once.freqMHz, once.excessDB, once.margin)
	}
	if len(once.sends) != 1 || len(once.assertions) != 1 || len(once.links) != 1 ||
		len(once.areas) != 1 || len(once.areas[0].Rings) != 1 || len(once.areas[0].Holes) != 1 {
		t.Errorf("came back with %d sends, %d checks, %d pinned links, areas %+v",
			len(once.sends), len(once.assertions), len(once.links), once.areas)
	}
	if twice := saved(); !reflect.DeepEqual(once, twice) {
		t.Errorf("opened and saved again, it changed:\n%+v\n%+v", once, twice)
	}
}
