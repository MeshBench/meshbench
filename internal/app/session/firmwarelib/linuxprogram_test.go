package firmwarelib

import (
	"debug/elf"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
)

// linuxProgram is the head of a program for Linux, which is as much of one as
// reading what it is needs.
func linuxProgram(t *testing.T, machine elf.Machine) string {
	t.Helper()
	b := make([]byte, 512)
	copy(b, "\x7fELF\x02\x01\x01")
	binary.LittleEndian.PutUint16(b[16:], uint16(elf.ET_EXEC))
	binary.LittleEndian.PutUint16(b[18:], uint16(machine))
	binary.LittleEndian.PutUint32(b[20:], 1)
	binary.LittleEndian.PutUint16(b[52:], 64)
	binary.LittleEndian.PutUint16(b[54:], 56)
	binary.LittleEndian.PutUint16(b[58:], 64)
	path := filepath.Join(t.TempDir(), "linux_repeater_", "program")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// Windows and macOS run a Linux program in the VM, so the import table must
// not turn it away for being one.
func TestALinuxProgramIsTakenWhereTheVMRunsIt(t *testing.T) {
	x86 := emulated.FileFacts{OS: "linux", Chip: "x86-64"}
	arm := emulated.FileFacts{OS: "linux", Chip: "arm64"}
	for _, c := range []struct {
		name         string
		f            emulated.FileFacts
		goos, goarch string
		vm           bool
		want         string
	}{
		{"windows", x86, "windows", "amd64", true, ""},
		{"mac", x86, "darwin", "arm64", true, ""},
		{"mac, built for a Pi", arm, "darwin", "arm64", true, "virtual machine"},
		{"linux", x86, "linux", "amd64", false, ""},
		{"linux, built for a Pi", arm, "linux", "amd64", false, "built for arm64"},
		{"a Windows program on a Mac", emulated.FileFacts{OS: "windows", Chip: "x86-64"}, "darwin", "arm64", true, "a program for Windows"},
	} {
		got := hostWhyNot(c.f, c.goos, c.goarch, c.vm)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// It can only run in the VM there, so it is imported ready to: a build that
// imports and then fails to start for want of a tick is one nobody can fix.
func TestALinuxProgramIsImportedReadyForTheVM(t *testing.T) {
	for _, vm := range []string{"", "1"} {
		t.Run("vm="+vm, func(t *testing.T) {
			store, _, ctx := browseBench(t)
			t.Setenv(linuxvm.EnvForce, vm)
			v, err := store.Do(ctx, "firmware.import_many", map[string]any{"items": []any{
				map[string]any{"path": linuxProgram(t, elf.EM_X86_64), "label": "port"},
			}})
			if err != nil {
				t.Fatal(err)
			}
			if row := v.(map[string]any)["rows"].([]imported)[0]; row.Version != "port" || row.Role != "simple_repeater" {
				t.Fatalf("imported as %+v", row)
			}
			path := filepath.Join(firmware.DefaultCacheDir(), "native", "port", firmware.NativeBinaryName("simple_repeater"))
			if ready := firmware.LoadBuildSettings(path).Linux != nil; ready != linuxvm.Wanted() {
				t.Errorf("starts as a Linux program: %v, want %v", ready, linuxvm.Wanted())
			}
		})
	}
}
