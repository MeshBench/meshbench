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

// Clearing the real-time counter is not a wrap. The model said it was, and
// Zephyr, which counts wraps to keep its time, put its clock a day and a half
// ahead on a RAK4631 and stopped it there: the board answered and never sent.
func TestLiveClearingTheCounterIsNotAWrap(t *testing.T) {
	words := readCounter(t, []string{
		"sysbus WriteDoubleWord 0x40011000 1", // start
		`emulation RunFor "0.1"`,
		"sysbus WriteDoubleWord 0x40011008 1", // clear
		`emulation RunFor "0.1"`,
		"sysbus ReadDoubleWord 0x40011104", // the wrap event
		`emulation RunFor "512"`,
		"sysbus ReadDoubleWord 0x40011104",
	})
	if len(words) != 2 {
		t.Fatalf("want two readings, got %v", words)
	}
	if words[0] != "0x00000000" {
		t.Errorf("a tenth of a second after a clear the counter says it wrapped: %s", words[0])
	}
	if words[1] != "0x00000001" {
		t.Errorf("after 512 s the counter has not wrapped: %s", words[1])
	}
}

// The counter ticks once it runs and TICK is unmasked, whichever the firmware
// does first. FreeRTOS unmasks and then starts: with no tick from that order,
// a build whose first wait is a single tick never came back from it.
func TestLiveTheCounterTicksWhicheverIsDoneFirst(t *testing.T) {
	const start, unmask = "sysbus WriteDoubleWord 0x40011000 1", "sysbus WriteDoubleWord 0x40011304 1"
	for name, order := range map[string][]string{
		"unmasked, then started": {unmask, start},
		"started, then unmasked": {start, unmask},
	} {
		t.Run(name, func(t *testing.T) {
			words := readCounter(t, append(order, `emulation RunFor "0.01"`, "sysbus ReadDoubleWord 0x40011100"))
			if len(words) != 1 || words[0] != "0x00000001" {
				t.Errorf("no tick in a hundredth of a second: %v", words)
			}
		})
	}
}

// readCounter runs the monitor's commands against the real-time counter on its
// own, with the processor halted, and answers what the reads among them said.
func readCounter(t *testing.T, commands []string) []string {
	t.Helper()
	if os.Getenv("MESHBENCH_LIVE") == "" {
		t.Skip("set MESHBENCH_LIVE=1")
	}
	bin, err := emulated.FindTool("renode")
	if err != nil {
		t.Skipf("no emulator: %v", err)
	}
	sup := emulated.SupportDir()
	lines := []string{
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_RealTimeCounter.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_TimerCounter.cs"),
		"i @" + filepath.Join(sup, "peripherals", "NRF52840_Interconnect.cs"),
		`mach create "rtc"`,
		"machine LoadPlatformDescription @platforms/cpus/nrf52840.repl",
		"sysbus Unregister sysbus.rtc1",
		`machine LoadPlatformDescriptionFromString "rtc1: Timers.NRF52840_RealTimeCounter @ sysbus 0x40011000 { numberOfEvents: 4 }"`,
		"cpu IsHalted true",
	}
	lines = append(append(lines, commands...), "quit")
	path := filepath.Join(t.TempDir(), "rtc.resc")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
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
		t.Fatalf("no readings:\n%s", out)
	}
	for i := range words {
		words[i] = strings.TrimSpace(words[i])
	}
	return words
}
