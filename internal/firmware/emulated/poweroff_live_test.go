package emulated_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// A chip in System OFF stays off on a low battery, and starts again when the
// cell passes the point its comparator was set to, or when USB goes in.
func TestLiveASwitchedOffChipWakesOnItsBatteryAndOnUSB(t *testing.T) {
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	bin, err := emulated.FindTool("renode")
	if err != nil {
		t.Skipf("no emulator: %v", err)
	}
	sup := emulated.SupportDir()
	const isOff, sleep = "sysbus.clock Off", "sleep 1"
	lines := []string{
		"i @" + filepath.Join(sup, "peripherals", "MeshBenchInputs.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_Clock.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_SAADC.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_LPCOMP.cs"),
		`mach create "power"`,
		"machine LoadPlatformDescription @platforms/cpus/nrf52840.repl",
		"sysbus Unregister sysbus.clock",
		"machine LoadPlatformDescription @" + filepath.Join(sup, "clock.repl"),
		"machine LoadPlatformDescription @" + filepath.Join(sup, "saadc.repl"),
		"machine LoadPlatformDescription @" + filepath.Join(sup, "lpcomp.repl"),
		// The program is one branch to itself, put back by every reset.
		"macro reset", `"""`,
		"sysbus WriteDoubleWord 0x20000000 0xE7FEE7FE",
		"sysbus.cpu SP 0x20001000",
		"sysbus.cpu PC 0x20000001",
		`"""`,
		"runMacro $reset",
		"sysbus.clock Vbus false",
		"start",
	}
	// A cell through a 1/3 divider at AIN7, against 3/8 of the supply.
	switchOff := []string{
		"sysbus.saadc SetInput 7 1365", // 3.0 V
		"sysbus WriteDoubleWord 0x40013504 7",
		"sysbus WriteDoubleWord 0x40013508 2",
		"sysbus WriteDoubleWord 0x40013520 1",
		"sysbus WriteDoubleWord 0x40013500 1",
		"sysbus WriteDoubleWord 0x40013000 1",
		"sysbus WriteDoubleWord 0x40000500 1",
		sleep, isOff,
	}
	lines = append(lines, switchOff...)
	lines = append(lines, "sysbus.saadc SetInput 7 1638", sleep, isOff) // 3.6 V
	lines = append(lines, "sysbus.saadc SetInput 7 1729", sleep, isOff) // 3.8 V
	lines = append(lines, switchOff...)
	lines = append(lines, "sysbus.clock Vbus true", sleep, isOff, "sysbus.clock Vbus false")
	lines = append(lines, switchOff...)
	lines = append(lines, "sysbus.clock PowerOn", sleep, isOff, "sysbus ReadDoubleWord 0x40000400", "quit")

	path := filepath.Join(t.TempDir(), "power.resc")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "--disable-xwt", "--console", "-e", "include @"+path).CombinedOutput()
	if err != nil && ctx.Err() != nil {
		t.Fatalf("renode did not finish: %v\n%s", err, out)
	}
	got := strings.Join(regexp.MustCompile(`(?m)^(True|False)\s*$`).FindAllString(string(out), -1), " ")
	got = strings.Join(strings.Fields(got), " ")
	if want := "True True False True False True False"; got != want {
		t.Fatalf("switched off at 3.0 V, 3.6 V, 3.8 V, 3.0 V, USB, 3.0 V, then powered on: got %q, want %q\n%s", got, want, out)
	}
	if !regexp.MustCompile(`(?m)^0x00000000\s*$`).Match(out) {
		t.Fatalf("a chip that was powered on gave a reset reason:\n%s", out)
	}
}
