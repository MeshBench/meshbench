package firmwarelib

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func browseBench(t *testing.T) (*state.Store, *session.Sim, context.Context) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	nodes := []scenario.Node{
		{Name: "hill", Kind: scenario.SimpleRepeater, Board: "Xiao_nrf52"},
		{Name: "phone", Kind: scenario.Companion, Board: "Xiao_nrf52"},
		{Name: "mast", Kind: scenario.SimpleRepeater, Board: "Heltec_v3"},
	}
	store := state.New(10)
	sim := &session.Sim{}
	sim.BuildSeeded(nodes, 869.618, 1)
	registerFirmwareLibrary(store, sim)
	registerFirmwareBrowse(store, sim)
	registerFirmwareWatch(store, sim)
	registerFirmwareDetail(store, sim)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go store.Run(ctx)
	return store, sim, ctx
}

// A folder of builds reads as a table before anything is imported: each file
// on the board its name says, the role its name says, and the nodes of that
// board and role, with what will not run turned away by its reason.
func TestInspectReadsAFolderAsATable(t *testing.T) {
	store, _, ctx := browseBench(t)
	dir := t.TempDir()
	if err := emulated.WriteUF2(filepath.Join(dir, "Xiao_nrf52_repeater-v1.19.0-a292187.uf2"), 0x27000, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.bin"), []byte("hello, not firmware"), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := store.Do(ctx, "firmware.inspect", map[string]any{"paths": []any{dir}})
	if err != nil {
		t.Fatal(err)
	}
	rows := v.(map[string]any)["rows"].([]browseRow)
	if len(rows) != 2 {
		t.Fatalf("%d rows", len(rows))
	}
	var app, junk browseRow
	for _, r := range rows {
		if strings.HasSuffix(r.File, ".uf2") {
			app = r
		} else {
			junk = r
		}
	}
	if !app.Runs || app.Board != "Xiao_nrf52" || app.Role != "simple_repeater" || app.Label != "v1.19.0" {
		t.Fatalf("the build read as %+v", app)
	}
	if len(app.Nodes) != 1 || app.Nodes[0] != "hill" {
		t.Fatalf("fits %v, want only the XIAO repeater", app.Nodes)
	}
	if junk.Runs || junk.Why == "" {
		t.Fatalf("a file that is not firmware was not turned away: %+v", junk)
	}
}

// The board a person chose is judged, not the guess: an nRF image put on an
// ESP32 board is refused by name.
func TestInspectJudgesTheChosenBoard(t *testing.T) {
	store, _, ctx := browseBench(t)
	p := filepath.Join(t.TempDir(), "mine.uf2")
	if err := emulated.WriteUF2(p, 0x27000, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	v, err := store.Do(ctx, "firmware.inspect", map[string]any{"items": []any{
		map[string]any{"path": p, "board": "Heltec_v3", "role": "simple_repeater"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	r := v.(map[string]any)["rows"].([]browseRow)[0]
	if r.Runs || !strings.Contains(r.Why, "nRF52840") {
		t.Fatalf("an nRF image on a Heltec V3 read as %+v", r)
	}
}

// Importing many is the import of each, with an Intel HEX image stored as a
// UF2 and pinned to the nodes it fits, and a refused file not stopping the
// rest.
func TestImportManyImportsConvertsAndPins(t *testing.T) {
	store, sim, ctx := browseBench(t)
	dir := t.TempDir()
	hexPath := filepath.Join(dir, "my_repeater.hex")
	hexText := ":020000040002F8\n:04700000AABBCCDD7E\n:04700400010203047E\n:00000001FF\n"
	if err := os.WriteFile(hexPath, []byte(hexText), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := store.Do(ctx, "firmware.import_many", map[string]any{"pin": true, "items": []any{
		map[string]any{"path": hexPath, "board": "Xiao_nrf52", "role": "simple_repeater", "label": "my-fix"},
		map[string]any{"path": filepath.Join(dir, "missing.uf2"), "board": "Xiao_nrf52", "role": "simple_repeater"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	out := v.(map[string]any)
	rows := out["rows"].([]imported)
	if out["imported"] != 1 || rows[0].Version == "" || rows[1].Why == "" {
		t.Fatalf("got %+v", rows)
	}
	if len(rows[0].Pinned) != 1 || rows[0].Pinned[0] != "hill" {
		t.Fatalf("pinned %v", rows[0].Pinned)
	}
	for _, n := range sim.Nodes() {
		if n.Name == "hill" && (n.Firmware.Version != rows[0].Version || n.Firmware.Board != "Xiao_nrf52") {
			t.Fatalf("hill is on %+v", n.Firmware)
		}
	}
	lib, err := store.Do(ctx, "firmware.library", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(toString(lib)), ".uf2") {
		t.Fatalf("the HEX build is not in the library as a UF2: %v", lib)
	}
}

func toString(v any) string {
	var b strings.Builder
	for _, r := range v.(map[string]any)["builds"].([]map[string]any) {
		p, _ := r["path"].(string)
		b.WriteString(p + "\n")
	}
	return b.String()
}

// Two files fitting the same nodes do not both claim them: the first in the
// table has them and the second says which file does.
func TestTheFirstFileInTheTableHasTheNode(t *testing.T) {
	store, _, ctx := browseBench(t)
	dir := t.TempDir()
	var items []any
	for _, n := range []string{"a.uf2", "b.uf2"} {
		p := filepath.Join(dir, n)
		if err := emulated.WriteUF2(p, 0x27000, make([]byte, 4096)); err != nil {
			t.Fatal(err)
		}
		items = append(items, map[string]any{"path": p, "board": "Xiao_nrf52", "role": "simple_repeater"})
	}
	v, err := store.Do(ctx, "firmware.inspect", map[string]any{"items": items})
	if err != nil {
		t.Fatal(err)
	}
	rows := v.(map[string]any)["rows"].([]browseRow)
	if len(rows[0].Nodes) != 1 || len(rows[1].Nodes) != 0 || rows[1].Taken["hill"] != "a.uf2" {
		t.Fatalf("first %v, second %v taken %v", rows[0].Nodes, rows[1].Nodes, rows[1].Taken)
	}
}

// A watched build is taken again when its file changes, and only then: the
// library copy follows the file, and the record of what was taken moves on.
func TestAWatchedBuildFollowsItsFile(t *testing.T) {
	store, _, ctx := browseBench(t)
	src := filepath.Join(t.TempDir(), "mine.uf2")
	if err := emulated.WriteUF2(src, 0x27000, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	v, err := store.Do(ctx, "firmware.import_many", map[string]any{"watch": true, "items": []any{
		map[string]any{"path": src, "board": "Xiao_nrf52", "role": "simple_repeater", "label": "dev"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if r := v.(map[string]any)["rows"].([]imported)[0]; r.Why != "" {
		t.Fatal(r.Why)
	}
	w, err := store.Do(ctx, "firmware.watching", nil)
	if err != nil {
		t.Fatal(err)
	}
	builds := w.(map[string]any)["builds"].([]map[string]any)
	if len(builds) != 1 || builds[0]["source"] != src {
		t.Fatalf("watching %v", builds)
	}
	before := builds[0]["source_sum"]
	if err := emulated.WriteUF2(src, 0x27000, bytes.Repeat([]byte{7}, 4096)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Do(ctx, "firmware.reload", map[string]any{"version": "dev", "board": "Xiao_nrf52"}); err != nil {
		t.Fatal(err)
	}
	w, _ = store.Do(ctx, "firmware.watching", nil)
	after := w.(map[string]any)["builds"].([]map[string]any)[0]["source_sum"]
	if after == before || after == "" {
		t.Fatalf("the record of what was taken did not move: %v", after)
	}
	lib, err := store.Do(ctx, "firmware.library", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	path := ""
	for _, b := range lib.(map[string]any)["builds"].([]map[string]any) {
		if b["version"] == "dev" {
			path, _ = b["path"].(string)
		}
	}
	r, err := emulated.SplitUF2(path)
	if err != nil || r[0].Data[0] != 7 {
		t.Fatalf("the library copy is not the new file: %v", err)
	}
	// A file that stops being a build for the board is refused, and the copy kept.
	if err := os.WriteFile(src, []byte("not firmware"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Do(ctx, "firmware.reload", map[string]any{"version": "dev", "board": "Xiao_nrf52"}); err == nil {
		t.Fatal("a file that is no longer firmware was taken")
	}
}

// The map and the Breadboard are two sessions on one library, and a changed
// build is for the nodes of both: one taking it does not settle it for the
// other.
func TestEverySessionTakesAWatchedBuildForItself(t *testing.T) {
	first, _, ctx := browseBench(t)
	second := state.New(10)
	sim := &session.Sim{}
	sim.BuildSeeded(nil, 869.618, 1)
	registerFirmwareLibrary(second, sim)
	registerFirmwareWatch(second, sim)
	go second.Run(ctx)
	src := filepath.Join(t.TempDir(), "mine.uf2")
	if err := emulated.WriteUF2(src, 0x27000, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Do(ctx, "firmware.import_many", map[string]any{"watch": true, "items": []any{
		map[string]any{"path": src, "board": "Xiao_nrf52", "role": "simple_repeater", "label": "dev"},
	}}); err != nil {
		t.Fatal(err)
	}
	took := func() any {
		if _, err := second.Do(ctx, "firmware.library", nil); err != nil {
			t.Fatal(err)
		}
		v, err := second.Do(ctx, "firmware.watching", nil)
		if err != nil {
			t.Fatal(err)
		}
		return v.(map[string]any)["builds"].([]map[string]any)[0]["source_sum"]
	}
	before := took()
	if err := emulated.WriteUF2(src, 0x27000, bytes.Repeat([]byte{7}, 4096)); err != nil {
		t.Fatal(err)
	}
	reload := map[string]any{"version": "dev", "board": "Xiao_nrf52"}
	if _, err := first.Do(ctx, "firmware.reload", reload); err != nil {
		t.Fatal(err)
	}
	if after := took(); after != before {
		t.Fatal("the second session thinks it has a build only the first took")
	}
	if _, err := second.Do(ctx, "firmware.reload", reload); err != nil {
		t.Fatal(err)
	}
	if took() == before {
		t.Fatal("the second session did not record what it took")
	}
}
