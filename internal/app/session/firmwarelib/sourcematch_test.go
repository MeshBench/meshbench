package firmwarelib

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// A source's file that says nothing of itself is matched to a board and a
// program, given a bootloader, and arrives in the library with both.
func TestAnUnknownFileIsMatchedAndFetchedWithWhatItNeeds(t *testing.T) {
	home := t.TempDir()
	for _, v := range []string{"XDG_CACHE_HOME", "LOCALAPPDATA", "XDG_CONFIG_HOME", "APPDATA"} {
		t.Setenv(v, home)
	}
	store, _ := session.Boot(session.Options{NoPrefs: true, Headless: true})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	go store.Run(ctx)
	dir := t.TempDir()
	boot := filepath.Join(t.TempDir(), "boot.zip")
	if err := emulated.WriteUF2(filepath.Join(dir, "gadget-2.0.uf2"), 0x27000, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	writeBootloader(t, boot, 1)
	do := func(verb string, p map[string]any) map[string]any {
		t.Helper()
		v, err := store.Do(ctx, verb, p)
		if err != nil {
			t.Fatalf("%s: %v", verb, err)
		}
		m, _ := v.(map[string]any)
		return m
	}
	id := do("firmware.source.add", map[string]any{"where": dir})["id"].(string)
	if n := do("firmware.source.names", map[string]any{"source": id})["count"]; n != 1 {
		t.Fatalf("%v names to match, want 1", n)
	}
	if n := do("firmware.builds", map[string]any{"source": id, "flash_only": true})["count"]; n != 0 {
		t.Fatalf("offered before it was matched: %v", n)
	}
	do("firmware.source.edit", map[string]any{"source": id, "matches": []any{
		map[string]any{"name": "gadget", "device": "Xiao_nrf52", "role": "simple_repeater"}}})
	needs := map[string]any{"source": id, "name": "gadget", "role": "simple_repeater"}
	with := func(k string, v any) map[string]any {
		p := map[string]any{k: v}
		for n, x := range needs {
			p[n] = x
		}
		return p
	}
	if _, err := store.Do(ctx, "firmware.source.needs", with("bootloader", filepath.Join(dir, "gadget-2.0.uf2"))); err == nil {
		t.Error("a firmware image was taken as a bootloader")
	}
	do("firmware.source.needs", with("bootloader", boot))
	do("firmware.source.needs", with("card_required", true))
	do("firmware.source.fetch", map[string]any{"source": id, "file": "gadget-2.0.uf2"})

	want := map[string]any{"version": id + "-gadget-2.0", "board": "Xiao_nrf52"}
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		v, err := store.Do(ctx, "firmware.details", want)
		if err == nil && v.(map[string]any)["on_disk"] == true {
			d := v.(map[string]any)
			if d["bootloader"] == "" || d["card_required"] != true {
				t.Errorf("fetched as %+v", d)
			}
			break
		}
		if time.Now().After(end) {
			t.Fatalf("never arrived: %v", err)
		}
	}
	if _, err := os.Stat(boot); err != nil {
		t.Errorf("the chosen file itself was touched: %v", err)
	}
}
