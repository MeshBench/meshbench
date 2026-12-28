package sources

import (
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/firmware/board"
)

// key folds a board name to letters and digits, so Heltec_v3, heltec-v3 and
// HELTEC V3 are one board.
func key(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// aliases are the names other publishers use for a board MeshBench has a
// profile for, folded. A name that only looks alike is a different board -
// heltec-v4-tft is not heltec_v4 - so nothing is matched by prefix.
var aliases = map[string]string{
	"tdeck":         "LilyGo_TDeck",
	"lilygotdeck":   "LilyGo_TDeck",
	"sensecapsolar": "SenseCap_Solar",
	"rak4631":       "RAK_4631",
	"heltecv3":      "Heltec_v3",
	"heltecv4":      "heltec_v4",
	"t114":          "Heltec_t114",
	// Zephyr's own names, which ZephCore publishes under.
	"heltecwifilora32v3":      "Heltec_v3",
	"heltecwifilora32v4":      "heltec_v4",
	"heltecwirelesstrackerv2": "heltec_tracker_v2",
	"lilygot3s3":              "LilyGo_T3S3_sx1262",
	// ZephCore builds its T-Beam for the v1.2 with an SX1262.
	"ttgotbeam": "Tbeam_SX1262",
	// Its XIAO S3 build drives the Wio-SX1262 kit's radio, which is on other
	// pins than the plain board's.
	"xiaoesp32s3":  "Xiao_S3_WIO",
	"xiaonrf52840": "Xiao_nrf52",
}

// Device is the board profile a published board name is, or "" when
// MeshBench has none.
func Device(published string) string {
	k := key(published)
	for _, b := range board.Boards() {
		if key(b.Name) == k {
			return b.Name
		}
	}
	return aliases[k]
}

// judge fills in a build's device and whether, and how, it runs here.
func judge(b *Build) { judgeFor(b, Device(b.Board)) }

// judgeFor is judge for a build known to be for a device.
func judgeFor(b *Build, device string) {
	b.Device = device
	b.Runs, b.Why = RunsFlashOnly, ""
	if b.Device == "" {
		b.Why = fmt.Sprintf("MeshBench has no profile for %s", b.Board)
		return
	}
	if !board.EmulationSupported(b.Device) {
		_, blocked := board.EmulatableBoards()
		b.Why = fmt.Sprintf("%s is not emulated yet: %s", b.Device, blocked[b.Device])
		return
	}
	p, _ := board.BoardByName(b.Device)
	nrf := strings.HasPrefix(p.MCU, "nRF52")
	switch {
	case strings.HasPrefix(b.Variant, "ota"):
		b.Why = "an over-the-air update package, not a whole image"
	case nrf && b.Format != "uf2" && b.Format != "zip":
		b.Why = "an nRF52 board runs its .uf2 image here, and this is a ." + b.Format
	case nrf && b.ownBoot && b.Bootloader == nil && b.Needs.Bootloader == "":
		b.Why = "it needs its publisher's own bootloader, which the page does not list"
	case !nrf && !b.Merged:
		b.Why = "the application alone, without the bootloader it needs to start"
	default:
		b.Runs = RunsEmulated
	}
}
