package firmwarelib

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// A folder added as a source offers its builds for the device they are for,
// one that only real hardware can run is refused with why, and one fetched
// lands in the library under the label it was listed with.
func TestAFolderSourcesBuildGoesIntoTheLibrary(t *testing.T) {
	home := t.TempDir()
	for _, v := range []string{"XDG_CACHE_HOME", "LOCALAPPDATA", "XDG_CONFIG_HOME", "APPDATA"} {
		t.Setenv(v, home)
	}
	builds := filepath.Join(t.TempDir(), "builds")
	_ = os.MkdirAll(builds, 0o755)
	for _, n := range []string{"RAK_4631_repeater-v1.19.0-r2.uf2", "RAK_4631_companion_radio_ble-v1.19.0-r2.uf2", "Heltec_v3_companion_radio_ble-v1.19.0-r2-merged.bin"} {
		if err := os.WriteFile(filepath.Join(builds, n), []byte("image "+n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	st, _ := session.Boot(session.Options{NoPrefs: true, Headless: true})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	go st.Run(ctx)

	v, err := st.Do(ctx, "firmware.source.add", map[string]any{"where": builds, "name": "My builds"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.(map[string]any)["id"].(string)

	v, err = st.Do(ctx, "firmware.builds", map[string]any{"device": "rak4631"})
	if err != nil {
		t.Fatal(err)
	}
	// Both RAK builds run: the nRF52 boards' Bluetooth is modelled.
	rows := v.(map[string]any)["builds"].([]map[string]any)
	if len(rows) != 2 || rows[0]["label"] != id+"-v1.19.0-r2" || rows[1]["label"] != id+"-v1.19.0-r2" || rows[0]["device"] != "RAK_4631" {
		t.Fatalf("RAK builds that run here: %v", rows)
	}

	// An ESP32 board's Bluetooth is not, so its Bluetooth companion is
	// listed only with flash-only builds, and refused a fetch.
	v, _ = st.Do(ctx, "firmware.builds", map[string]any{"device": "Heltec_v3"})
	if n := v.(map[string]any)["count"]; n != 0 {
		t.Errorf("Heltec V3 builds that run here: %v, want 0", n)
	}
	v, _ = st.Do(ctx, "firmware.builds", map[string]any{"device": "Heltec_v3", "flash_only": true})
	if n := v.(map[string]any)["count"]; n != 1 {
		t.Errorf("with flash-only: %v builds, want 1", n)
	}
	_, err = st.Do(ctx, "firmware.source.fetch", map[string]any{"source": id, "file": "Heltec_v3_companion_radio_ble-v1.19.0-r2-merged.bin"})
	if err == nil || !strings.Contains(err.Error(), "runs only on real hardware") {
		t.Errorf("an ESP32 Bluetooth companion was fetched: %v", err)
	}
	if _, err := st.Do(ctx, "firmware.source.fetch", map[string]any{"source": id, "file": "RAK_4631_repeater-v1.19.0-r2.uf2"}); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "meshbench", "firmware", "board", "RAK_4631", "simple_repeater@"+id+"-v1.19.0-r2.uf2")
	for i := 0; i < 100; i++ {
		if _, err := os.Stat(want); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("the fetched build is not in the library: %v", err)
	}
	v, _ = st.Do(ctx, "firmware.builds", map[string]any{"device": "RAK_4631"})
	for _, r := range v.(map[string]any)["builds"].([]map[string]any) {
		if r["file"] == "RAK_4631_repeater-v1.19.0-r2.uf2" && r["on_disk"] != true {
			t.Errorf("a fetched build is not marked on disk: %v", r)
		}
	}
	if _, err := st.Do(ctx, "firmware.source.remove", map[string]any{"source": "meshcore"}); err == nil {
		t.Error("a listed source was removed")
	}
}
