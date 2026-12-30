package emulated_test

import (
	"context"
	"fmt"
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// Programming flash only clears bits, and firmware packs records on that:
// Stage0's journal writes a whole word with 0xFF in the lanes the previous
// record owns. The bus used to replace the word, so that record's CRC turned
// to FF FF, the journal read as empty, and an OTA apply halted Stage0 until
// the watchdog fired. This programs a word over a written one and reads back.
func TestLiveFlashProgrammingOnlyClearsBits(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	bin, err := emulated.FindTool("renode")
	if err != nil {
		t.Skipf("no emulator: %v", err)
	}
	sup := emulated.SupportDir()
	const at = "0xEB054" // a word in a journal page, at offset 84
	script := strings.Join([]string{
		"i @" + filepath.Join(sup, "peripherals", "FlashWear.cs"),
		"i @" + filepath.Join(sup, "peripherals", "PowerCut.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_NVMC.cs"),
		`mach create "nvmc"`,
		"machine LoadPlatformDescription @platforms/cpus/nrf52840.repl",
		"machine LoadPlatformDescription @" + filepath.Join(sup, "nvmc.repl"),
		// Erase the page, then program the record's last two bytes.
		"sysbus WriteDoubleWord 0x4001E504 2",
		"sysbus WriteDoubleWord 0x4001E508 0xEB000",
		"sysbus WriteDoubleWord 0x4001E504 0",
		"sysbus WriteDoubleWord 0x4001E504 1",
		"sysbus WriteDoubleWord " + at + " 0xFFFF3412",
		"sysbus WriteDoubleWord 0x4001E504 0",
		// The next record starts two bytes in, with ones over the first two.
		"sysbus WriteDoubleWord 0x4001E504 1",
		"sysbus WriteDoubleWord " + at + " 0xA55AFFFF",
		"sysbus WriteDoubleWord 0x4001E504 0",
		"sysbus ReadDoubleWord " + at,
		"quit",
	}, "\n")
	out := runMonitor(t, bin, script)
	words := regexp.MustCompile(`(?m)^0x[0-9A-Fa-f]{8}\s*$`).FindAllString(out, -1)
	if len(words) == 0 {
		t.Fatalf("no word read back:\n%s", out)
	}
	if got := strings.ToUpper(strings.TrimSpace(words[len(words)-1])); got != "0XA55A3412" {
		t.Errorf("read back %s, want 0xA55A3412: the ones written over 0x3412 must leave it", got)
	}
}

// A page erase holds READY low for its 85 ms, as it does on the part.
func TestLiveFlashEraseTakesItsTime(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	bin, err := emulated.FindTool("renode")
	if err != nil {
		t.Skipf("no emulator: %v", err)
	}
	sup := emulated.SupportDir()
	const ready = "sysbus ReadDoubleWord 0x4001E400"
	out := runMonitor(t, bin, strings.Join([]string{
		"i @" + filepath.Join(sup, "peripherals", "FlashWear.cs"),
		"i @" + filepath.Join(sup, "peripherals", "PowerCut.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_NVMC.cs"),
		`mach create "nvmc"`,
		"machine LoadPlatformDescription @platforms/cpus/nrf52840.repl",
		"machine LoadPlatformDescription @" + filepath.Join(sup, "nvmc.repl"),
		"cpu IsHalted true",
		"sysbus WriteDoubleWord 0x4001E504 2",
		"sysbus WriteDoubleWord 0x4001E508 0xEB000",
		ready,
		`emulation RunFor "0.080"`,
		ready,
		`emulation RunFor "0.010"`,
		ready,
		"quit",
	}, "\n"))
	got := regexp.MustCompile(`(?m)^0x0000000[01]\s*$`).FindAllString(out, -1)
	if len(got) != 3 {
		t.Fatalf("want three readings of READY, got %d:\n%s", len(got), out)
	}
	for i, want := range []string{"0", "0", "1"} {
		if !strings.HasSuffix(strings.TrimSpace(got[i]), want) {
			t.Errorf("reading %d is %s, want READY %s", i, strings.TrimSpace(got[i]), want)
		}
	}
}

// runMonitor runs a monitor script and gives back what it printed.
func runMonitor(t *testing.T, bin, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nvmc.resc")
	if err := os.WriteFile(path, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "--disable-xwt", "--console", "-e", "include @"+path).CombinedOutput()
	if err != nil && ctx.Err() != nil {
		t.Fatalf("renode did not finish: %v\n%s", err, out)
	}
	return string(out)
}

// Power that goes half way through an erase leaves the page neither as it was
// nor blank, and says which page it was.
func TestLiveAPowerCutLeavesAnEraseHalfDone(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	bin, err := emulated.FindTool("renode")
	if err != nil {
		t.Skipf("no emulator: %v", err)
	}
	dir := t.TempDir()
	cut, kept := filepath.Join(dir, "power-cut"), filepath.Join(dir, "kept.bin")
	if err := os.WriteFile(cut, []byte("now"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MESHBENCH_POWER_CUT", cut)
	t.Setenv("MESHBENCH_FLASH_KEEP", kept)
	t.Setenv("MESHBENCH_FLASH_KEEP_START", fmt.Sprint(0xED000))
	sup := emulated.SupportDir()
	out := runMonitor(t, bin, strings.Join([]string{
		"i @" + filepath.Join(sup, "peripherals", "FlashWear.cs"),
		"i @" + filepath.Join(sup, "peripherals", "PowerCut.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_NVMC.cs"),
		`mach create "nvmc"`,
		"machine LoadPlatformDescription @platforms/cpus/nrf52840.repl",
		"machine LoadPlatformDescription @" + filepath.Join(sup, "nvmc.repl"),
		"cpu IsHalted true",
		"sysbus WriteDoubleWord 0x4001E504 2",
		"sysbus WriteDoubleWord 0x4001E508 0xED000",
		`emulation RunFor "0.040"`,
		"sysbus ReadDoubleWord 0x4001E400",
		"quit",
	}, "\n"))
	during, err := os.ReadFile(cut + ".done")
	if err != nil || !strings.Contains(string(during), "0xED000") {
		t.Fatalf("the cut said %q (%v):\n%s", during, err, out)
	}
	left, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	risen := 0
	for _, b := range left[:4096] {
		risen += bits.OnesCount8(b)
	}
	if share := float64(risen) / (4096 * 8); share < 0.4 || share > 0.55 {
		t.Errorf("%.0f%% of the page's bits had risen 40 ms into an 85 ms erase, want about 47%%", share*100)
	}
}

// An address between the chip's memories is a bus fault; the memories either
// side of it still answer.
func TestLiveAnAddressTheChipLacksFaults(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	bin, err := emulated.FindTool("renode")
	if err != nil {
		t.Skipf("no emulator: %v", err)
	}
	sup := emulated.SupportDir()
	path := filepath.Join(t.TempDir(), "gap.resc")
	script := strings.Join([]string{
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_NoMemory.cs"),
		`mach create "gap"`,
		"machine LoadPlatformDescription @platforms/cpus/nrf52840.repl",
		"machine LoadPlatformDescription @" + filepath.Join(sup, "nomemory.repl"),
		"sysbus ReadDoubleWord 0x2003FFFC",
		"sysbus ReadDoubleWord 0x000FFFFC",
		"sysbus ReadDoubleWord 0x20040000",
	}, "\n")
	if err := os.WriteFile(path, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--disable-xwt", "--console", "-e", "include @"+path)
	cmd.Stdin = strings.NewReader("quit\n")
	out, _ := cmd.CombinedOutput()
	got := regexp.MustCompile(`bus fault: read of 0x[0-9A-F]{8}`).FindAllString(string(out), -1)
	if len(got) != 1 || !strings.HasSuffix(got[0], "0x20040000") {
		t.Errorf("faults %q, want the one at 0x20040000:\n%s", got, out)
	}
}
