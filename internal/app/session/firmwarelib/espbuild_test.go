package firmwarelib

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// writePlatformIOBuild lays down what `pio run` leaves for a Heltec V3.
func writePlatformIOBuild(t *testing.T, fill byte) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".pio", "build", "Heltec_v3_repeater")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	table := bytes.Repeat([]byte{0xFF}, 0xC00)
	copy(table, []byte{0xAA, 0x50, 0, 0x10, 0, 0, 1, 0, 0, 0, 0x10, 0})
	writeApp(t, filepath.Join(dir, "firmware.bin"), 0xA000, fill)
	writeApp(t, filepath.Join(dir, "bootloader.bin"), 0x3000, 0x22)
	if err := os.WriteFile(filepath.Join(dir, "partitions.bin"), table, 0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "firmware.bin")
}

func writeApp(t *testing.T, path string, n int, fill byte) {
	t.Helper()
	b := bytes.Repeat([]byte{fill}, n)
	b[0], b[3] = 0xE9, 0x3F
	binary.LittleEndian.PutUint16(b[12:], 9)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// What a plain build leaves goes in as it is: the folder is one row, named by
// its environment, and the library holds a whole flash that follows the build.
func TestAPlatformIOBuildImportsWithoutAMergeStep(t *testing.T) {
	store, _, ctx := browseBench(t)
	src := writePlatformIOBuild(t, 0x11)
	v, err := store.Do(ctx, "firmware.inspect", map[string]any{"paths": []any{filepath.Dir(src)}})
	if err != nil {
		t.Fatal(err)
	}
	rows := v.(map[string]any)["rows"].([]browseRow)
	if len(rows) != 1 || !rows[0].Runs || rows[0].Board != "Heltec_v3" || rows[0].Role != "simple_repeater" || rows[0].Label != "local" {
		t.Fatalf("read as %+v", rows)
	}
	v, err = store.Do(ctx, "firmware.import", map[string]any{"path": src, "board": "Heltec_v3", "role": "simple_repeater", "label": "local"})
	if err != nil {
		t.Fatal(err)
	}
	path := v.(map[string]any)["path"].(string)
	appByte := func() byte {
		b, err := os.ReadFile(path)
		if err != nil || !emulated.HasPartitionTable(b) || len(b) != 0x10000+0xA000 {
			t.Fatalf("not a whole flash: %d bytes, %v", len(b), err)
		}
		return b[0x10001]
	}
	if got := appByte(); got != 0x11 {
		t.Fatalf("the application is %#x", got)
	}
	writeApp(t, src, 0xA000, 0x33)
	if _, err := store.Do(ctx, "firmware.reload", map[string]any{"version": "local", "board": "Heltec_v3"}); err != nil {
		t.Fatal(err)
	}
	if got := appByte(); got != 0x33 {
		t.Fatalf("the reload left %#x", got)
	}
}
