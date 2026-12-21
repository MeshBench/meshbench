package firmware

// How a build made for a Linux board is started on this machine.
//
// Such a build is an ordinary Linux program that drives an SX1262 through
// /dev/spidev and /dev/gpiochip. Nothing in it knows about MeshBench, so it
// is run unmodified with virtual-sx1262's preload library underneath, which
// answers those devices from the chip model and keeps the program's clock in
// step with the engine. What the program wants on its command line is its own
// business and differs between builds, so it is a setting of the build, with
// the values MeshBench knows filled into it.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// LinuxLaunch is a Linux build's command line and the board it expects.
type LinuxLaunch struct {
	// Args is the program's command line after its path. Placeholders in
	// braces are filled in per node - see LinuxPlaceholders - and the result
	// is split on spaces, with no quoting.
	Args string `json:"args,omitempty"`
	// Env is extra environment, one KEY=value a line.
	Env string `json:"env,omitempty"`
	// SPIDev and GPIOChip are the paths the program opens for its radio.
	SPIDev   string `json:"spidev,omitempty"`
	GPIOChip string `json:"gpiochip,omitempty"`
	// The gpiochip lines the radio is wired to.
	DIO1  int `json:"dio1"`
	Busy  int `json:"busy"`
	NSS   int `json:"nss"`
	Reset int `json:"reset"`
}

// LinuxPlaceholders are what Args may name, and what each becomes.
var LinuxPlaceholders = []string{
	"{data} the node's own directory",
	"{freq_mhz} {sf} {bw_khz} {cr} the node's radio; cr is the denominator, 5 for 4/5",
	"{spidev} {gpiochip} {dio1} {busy} {nss} {reset} the wiring above",
}

// LinuxRadio is the node's radio, as a Linux build is told it.
type LinuxRadio struct {
	FreqMHz, BandwidthKHz float64
	SF, CodingRate        int // CodingRate as the native bridge takes it: 1 for 4/5
}

// LinuxPreset is a starting point for a family of builds.
type LinuxPreset struct {
	Name   string      `json:"name"`
	Launch LinuxLaunch `json:"launch"`
}

// LinuxPresets are offered when a Linux build is set up. They are data, not
// cases in the code: a build that wants something else is given it by hand.
var LinuxPresets = []LinuxPreset{{
	// MeshCore's Linux port reads key=value settings after its options. The
	// lines are its default for a Raspberry Pi with an SX1262 HAT.
	Name: "MeshCore Linux",
	Launch: LinuxLaunch{
		Args: "-c /dev/null -d {data}/linux-data spi_dev={spidev} gpio_chip={gpiochip} " +
			"lora_dio_1={dio1} lora_busy={busy} lora_reset={reset} lora_nss={nss} " +
			"lora_freq={freq_mhz} lora_sf={sf} lora_bw={bw_khz} lora_cr={cr}",
		SPIDev: "/dev/spidev0.0", GPIOChip: "/dev/gpiochip0",
		DIO1: 16, Busy: 20, NSS: 21, Reset: 18,
	},
}}

// EnvPreload names the preload library outright, ahead of the tools directory.
const EnvPreload = "MESHBENCH_PRELOAD"

// ErrLinuxHost is a Linux build on a machine that is not Linux.
var ErrLinuxHost = errors.New("a build for a Linux board runs only on a Linux computer for now")

// PreloadLibrary finds virtual-sx1262's preload library, which arrives with
// the chip model the resource manager fetches.
func PreloadLibrary() (string, error) {
	if runtime.GOOS != "linux" {
		return "", ErrLinuxHost
	}
	p := os.Getenv(EnvPreload)
	if p == "" {
		dir, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		p = filepath.Join(dir, "meshbench", "tools", "virtual-sx1262-linux-amd64", "lib",
			"libmeshbench-preload.so")
	}
	if _, err := os.Stat(p); err != nil { //nolint:gosec // G703: the operator's own path, like the variable
		return "", fmt.Errorf("a Linux build needs libmeshbench-preload.so, which comes "+
			"with the chip model; fetch it under Setup (looked at %s)", p)
	}
	return p, nil
}

// Command is the program's arguments and the environment it is started with.
func (l LinuxLaunch) Command(r LinuxRadio, dataDir, bridge, preload string, seed uint32) ([]string, []string) {
	cr := ""
	if r.CodingRate != 0 {
		cr = strconv.Itoa(r.CodingRate + 4)
	}
	fill := strings.NewReplacer(
		"{data}", dataDir,
		"{freq_mhz}", strconv.FormatFloat(r.FreqMHz, 'f', -1, 64),
		"{sf}", strconv.Itoa(r.SF),
		"{bw_khz}", strconv.FormatFloat(r.BandwidthKHz, 'f', -1, 64),
		"{cr}", cr,
		"{spidev}", l.SPIDev, "{gpiochip}", l.GPIOChip,
		"{dio1}", strconv.Itoa(l.DIO1), "{busy}", strconv.Itoa(l.Busy),
		"{nss}", strconv.Itoa(l.NSS), "{reset}", strconv.Itoa(l.Reset),
	)
	env := []string{
		"LD_PRELOAD=" + preload,
		"MESHBENCH_BRIDGE=" + bridge,
		"MESHBENCH_SEED=" + strconv.FormatUint(uint64(seed), 10),
		"MESHBENCH_SPIDEV=" + l.SPIDev,
		"MESHBENCH_GPIOCHIP=" + l.GPIOChip,
		"MESHBENCH_PIN_DIO1=" + strconv.Itoa(l.DIO1),
		"MESHBENCH_PIN_BUSY=" + strconv.Itoa(l.Busy),
		"MESHBENCH_PIN_NSS=" + strconv.Itoa(l.NSS),
		"MESHBENCH_PIN_RESET=" + strconv.Itoa(l.Reset),
	}
	for _, line := range strings.Split(l.Env, "\n") {
		if line = strings.TrimSpace(line); strings.Contains(line, "=") {
			env = append(env, fill.Replace(line))
		}
	}
	return strings.Fields(fill.Replace(l.Args)), env
}

// Check refuses a launch that could not drive a radio.
func (l LinuxLaunch) Check() error {
	if l.SPIDev == "" || l.GPIOChip == "" {
		return errors.New("a Linux build needs the spidev and gpiochip paths it opens")
	}
	if l.SPIDev == l.GPIOChip {
		return errors.New("the spidev and gpiochip paths must differ")
	}
	pins := map[int]bool{}
	for _, p := range []int{l.DIO1, l.Busy, l.NSS, l.Reset} {
		if p < 0 || pins[p] {
			return errors.New("DIO1, BUSY, NSS and RESET need four different lines, none negative")
		}
		pins[p] = true
	}
	return nil
}
