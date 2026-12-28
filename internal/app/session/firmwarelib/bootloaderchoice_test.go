package firmwarelib

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// writeBootloader writes an update package holding a SoftDevice 7.3.0 and a
// bootloader made of one repeated byte.
func writeBootloader(t *testing.T, path string, fill byte) {
	t.Helper()
	const softDevice, info = 0x26000, 0x2004 // the info struct, past the MBR's page
	bin := bytes.Repeat([]byte{0x5D}, softDevice+0x1000)
	binary.LittleEndian.PutUint32(bin[info:], 0x51B1E5DB)
	binary.LittleEndian.PutUint32(bin[info+4:], 0x27000)
	binary.LittleEndian.PutUint16(bin[info+8:], 0x0123)
	copy(bin[softDevice:], bytes.Repeat([]byte{fill}, 0x1000))
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	w, _ := z.Create("manifest.json")
	_, _ = fmt.Fprintf(w, `{"manifest":{"softdevice_bootloader":{"bin_file":"b.bin","sd_size":%d,"bl_size":4096}}}`, softDevice)
	w, _ = z.Create("b.bin")
	_, _ = w.Write(bin)
	_ = z.Close()
	if err := os.WriteFile(path, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Somebody building a bootloader and the firmware that needs it has both on
// the bench: a rebuilt bootloader is a change to the build, and is taken with
// it, leaving no copy of the last one behind.
func TestARebuiltBootloaderIsTakenWithItsBuild(t *testing.T) {
	store, _, ctx := browseBench(t)
	dir := t.TempDir()
	src, boot := filepath.Join(dir, "mine.uf2"), filepath.Join(dir, "boot.zip")
	if err := emulated.WriteUF2(src, 0x27000, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	writeBootloader(t, boot, 1)
	do := func(verb string, p map[string]any) map[string]any {
		t.Helper()
		v, err := store.Do(ctx, verb, p)
		if err != nil {
			t.Fatalf("%s: %v", verb, err)
		}
		return v.(map[string]any)
	}
	id := func(more ...any) map[string]any {
		p := map[string]any{"version": "dev", "board": "Xiao_nrf52"}
		for i := 0; i < len(more); i += 2 {
			p[more[i].(string)] = more[i+1]
		}
		return p
	}
	do("firmware.import_many", map[string]any{"watch": true, "items": []any{
		map[string]any{"path": src, "board": "Xiao_nrf52", "role": "simple_repeater", "label": "dev"},
	}})
	do("firmware.update", id("bootloader", boot))
	first, _ := do("firmware.details", id())["bootloader"].(string)
	row := do("firmware.watching", nil)["builds"].([]map[string]any)[0]
	if first == "" || row["bootloader_source"] != boot {
		t.Fatalf("bootloader %q, watching %v", first, row)
	}
	now, err := firmware.BuildSettings{Source: src, BootloaderSource: boot}.Sum()
	if err != nil || row["source_sum"] != now {
		t.Fatalf("choosing a bootloader left the build looking changed: %v, want %v (%v)", row["source_sum"], now, err)
	}

	writeBootloader(t, boot, 2)
	if again, _ := (firmware.BuildSettings{Source: src, BootloaderSource: boot}).Sum(); again == now {
		t.Fatal("a rebuilt bootloader does not count as a change")
	}
	do("firmware.reload", id())
	second, _ := do("firmware.details", id())["bootloader"].(string)
	if second == first || second == "" {
		t.Fatalf("after the rebuild the bootloader is %q, was %q", second, first)
	}
	if _, err := os.Stat(firmware.BuildSettings{Bootloader: first}.BootloaderPath()); !os.IsNotExist(err) {
		t.Errorf("the last bootloader was left behind: %v", err)
	}
	do("firmware.update", id("bootloader", ""))
	if left := do("firmware.details", id())["bootloader"]; left != "" {
		t.Errorf("back on the maker's, the build still names %v", left)
	}
}
