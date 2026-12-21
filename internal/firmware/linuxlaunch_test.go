package firmware_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// The MeshCore Linux preset, filled in for a node, is the command line the
// unmodified program was proven to run under.
func TestALinuxBuildIsToldTheNodesRadioAndWiring(t *testing.T) {
	l := firmware.LinuxPresets[0].Launch
	l.Env = "EXTRA={data}/x\nnot a setting"
	radio := firmware.LinuxRadio{FreqMHz: 869.618, BandwidthKHz: 62.5, SF: 8, CodingRate: 1}
	args, env := l.Command(radio, "/n", "127.0.0.1:9", "/p.so", 7)
	got := strings.Join(args, " ")
	for _, want := range []string{"-d /n/linux-data", "lora_freq=869.618", "lora_sf=8",
		"lora_bw=62.5", "lora_cr=5", "lora_dio_1=16", "spi_dev=/dev/spidev0.0"} {
		if !strings.Contains(got, want) {
			t.Errorf("command line %q lacks %q", got, want)
		}
	}
	for _, want := range []string{"LD_PRELOAD=/p.so", "MESHBENCH_BRIDGE=127.0.0.1:9",
		"MESHBENCH_SEED=7", "MESHBENCH_PIN_NSS=21", "EXTRA=/n/x"} {
		if !slices.Contains(env, want) {
			t.Errorf("environment %q lacks %q", env, want)
		}
	}
	if len(env) != 10 {
		t.Errorf("a line with no = became a setting: %q", env)
	}
}

func TestALinuxLaunchThatCannotDriveARadioIsRefused(t *testing.T) {
	ok := firmware.LinuxPresets[0].Launch
	if err := ok.Check(); err != nil {
		t.Fatalf("the preset is refused: %v", err)
	}
	shared := ok
	shared.Busy = shared.DIO1
	noDev := ok
	noDev.SPIDev = ""
	for name, l := range map[string]firmware.LinuxLaunch{"shared line": shared, "no spidev": noDev} {
		if l.Check() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
