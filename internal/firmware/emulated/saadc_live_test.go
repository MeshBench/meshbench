package emulated_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// Meshtastic measures the chip's own supply before it does anything else and
// waits, blinking, until it is safe. The converter read nothing there, so on
// every nRF52 board it ran and neither said nor drew a thing.
func TestLiveTheChipsSupplyReadsAsASupply(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	bin, err := emulated.FindTool("renode")
	if err != nil {
		t.Skipf("no emulator: %v", err)
	}
	sup := emulated.SupportDir()
	script := strings.Join([]string{
		"i @" + filepath.Join(sup, "peripherals", "MeshBenchInputs.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_SAADC.cs"),
		`mach create "saadc"`,
		"machine LoadPlatformDescription @platforms/cpus/nrf52840.repl",
		"machine LoadPlatformDescription @" + filepath.Join(sup, "saadc.repl"),
		"sysbus WriteDoubleWord 0x40007510 9",          // channel 0 on the supply
		"sysbus WriteDoubleWord 0x40007518 0",          // gain 1/6 of the 0.6 V reference
		"sysbus WriteDoubleWord 0x400075F0 2",          // 12 bits
		"sysbus WriteDoubleWord 0x4000762C 0x20001000", // the result's address
		"sysbus WriteDoubleWord 0x40007630 1",
		"sysbus WriteDoubleWord 0x40007004 1",
		"sysbus ReadDoubleWord 0x20001000",
		"quit",
	}, "\n")
	path := filepath.Join(t.TempDir(), "saadc.resc")
	if err := os.WriteFile(path, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "--disable-xwt", "--console", "-e", "include @"+path).CombinedOutput()
	if err != nil && ctx.Err() != nil {
		t.Fatalf("renode did not finish: %v\n%s", err, out)
	}
	words := regexp.MustCompile(`(?m)^0x[0-9A-Fa-f]{8}\s*$`).FindAllString(string(out), -1)
	if len(words) == 0 {
		t.Fatalf("no reading came back:\n%s", out)
	}
	raw, err := strconv.ParseUint(strings.TrimSpace(words[len(words)-1]), 0, 32)
	if err != nil {
		t.Fatal(err)
	}
	if volts := float64(raw&0xFFFF) * 3.6 / 4096; volts < 3.2 || volts > 3.4 {
		t.Errorf("the supply reads %.2f V, want 3.3", volts)
	}
}
