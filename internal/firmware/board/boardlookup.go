package board

import (
	"fmt"
	"sort"
	"strings"
)

// Boards returns the profiles, sorted.
func Boards() []Board {
	out := make([]Board, len(boards))
	copy(out, boards)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// renamedBoards maps names this project used to publish to the ones it uses now.
//
// A fixture on someone's disk names its boards, and renaming one here would
// otherwise stop that fixture loading with "no board profile named". The names
// on the left were ours; the names on the right are the ones the firmware
// release publishes, which is what an image is fetched by.
var renamedBoards = map[string]string{
	"RAK4631":       "RAK_4631",
	"Xiao_nRF52840": "Xiao_nrf52",
}

// BoardByName looks one up, case-insensitively.
func BoardByName(name string) (Board, error) {
	for from, to := range renamedBoards {
		if strings.EqualFold(from, name) {
			name = to
			break
		}
	}
	for _, b := range boards {
		if strings.EqualFold(b.Name, name) {
			return b, nil
		}
	}
	var names []string
	for _, b := range boards {
		names = append(names, b.Name)
	}
	sort.Strings(names)
	return Board{}, fmt.Errorf("scenario: no board profile named %q; have %s",
		name, strings.Join(names, ", "))
}

// EmulationVerified lists the boards whose firmware has actually been booted
// under emulation and driven its radio.
//
// The one place to edit as hardware becomes supported. Support is a claim about
// a specific board, not about its MCU: the radio sits on a different SPI
// controller and different pins from one board to the next, and a wrong pin
// produces a driver reporting no chip, which reads as a broken emulator rather
// than a wrong number. So a board joins this list when someone has watched its
// published image come up, and not before.
//
// The wiring itself lives on the Board, in QEMUWiring. This is the shorter
// question of whether anyone has confirmed it.
var EmulationVerified = []string{
	// Its published repeater-v1.17.0 image passed every column of the probe:
	// build, boot, radio, tx, rx, flood and power. It needs the CryptoCell's
	// hash and AES engines to answer a login, and its QSPI flash to stage an
	// update, and both are modelled.
	"SenseCap_Solar",
	"Generic_E22_sx1262",
	"RAK_4631",
	"Heltec_t114",
	"Heltec_t096",
	// Both were unreachable until they were named for the build that makes
	// their image, and both went straight through on the first probe after
	// that: build, boot, radio, tx, rx, flood.
	"Xiao_nrf52",
	"Heltec_mesh_solar",

	// The ESP32 side, added when the board probe agreed about all of them.
	//
	// The bar is what the six above cleared: the published image builds,
	// boots, brings its radio up, transmits unprompted and hears a neighbour.
	// It is deliberately not the flood column, which fails for most of this
	// list including boards that were on it from the start - that row is
	// measuring the repeater's own forwarding policy against a stimulus it
	// half-duplexes through, and it has never been the question of whether
	// the wiring is right.
	//
	// The T-Deck was the last of them and failed reception until the day the
	// converter, the analog bus and the front end were answered; it passes
	// now, which is what put it here rather than a wish to run wadamesh on
	// something.
	"Heltec_v3",
	"heltec_v4",
	"Heltec_WSL3",
	"Heltec_Wireless_Tracker",
	"LilyGo_T3S3_sx1262",
	"LilyGo_TDeck",
	"Ebyte_EoRa-S3",
	"Xiao_S3",
	"Xiao_S3_WIO",
	"RAK_3112",
	// Probed for #603 against v1.17.1: build, boot, radio, tx, rx and flood
	// all passed. The E290's e-paper panel is still not drawn - the board
	// runs, its display is the gap.
	"Heltec_E290",
	"heltec_tracker_v2",
	// Every column passed against v1.19.0.
	"Station_G2",
	// Probed against v1.17.1: build, boot, radio, tx, rx and flood passed on
	// each. The e-paper panels are not drawn.
	"Tbeam_SX1262",
	"Station_G3_ESP32",
	"LilyGo_TBeam_1W",
	"Heltec_Wireless_Paper",
	"Heltec_E213",
}

// EmulationSupported reports whether a board can be run under emulation today.
//
// Exported because the firmware catalogue filters published images with it: an
// image for a board with no verified wiring cannot be pointed at a radio, and
// offering it would fail when someone presses run rather than here.
func EmulationSupported(board string) bool { return isEmulationVerified(board) }

// isEmulationVerified reports whether a board is on that list.
func isEmulationVerified(name string) bool {
	for _, n := range EmulationVerified {
		if strings.EqualFold(n, name) {
			return true
		}
	}
	return false
}

// EmulatableBoards is what the firmware picker should offer for an emulated
// node, and why the rest are missing.
//
// This replaced a version that returned names only. The reasons are the point:
// a board is missing for a specific reason and the operator should be told it.
//
// Returned together on purpose. A picker that silently lists three boards out of
// ninety reads as a broken feature; one that says "SX1268 radio, not modelled"
// reads as a fact, and the operator stops looking for the option.
func EmulatableBoards() (ok []Board, blocked map[string]string) {
	blocked = map[string]string{}
	for _, b := range Boards() {
		// Either wiring counts. Gating on QEMU alone meant a board wired for
		// Renode could never be emulable however thoroughly it had been
		// verified - RAK_4631 sat on EmulationVerified and still reported
		// "wiring not yet verified", because the only branch that could admit
		// it asked for the wrong emulator.
		switch {
		case (b.QEMU != nil || b.Renode != nil) && isEmulationVerified(b.Name):
			ok = append(ok, b)
		case b.QEMU != nil || b.Renode != nil:
			blocked[b.Name] = "its wiring is written down and has never been booted"
		case b.Radio != "SX1262":
			blocked[b.Name] = b.Radio + " radio, not modelled"
		case strings.HasPrefix(b.MCU, "nRF52"):
			// Not a licensing block - see docs/licence.md, DevZone case 362437.
			// Every other nRF52 board still needs the same Renode wiring
			// RAK4631 got: watched booting under its own published image
			// before it can join EmulationVerified.
			blocked[b.Name] = "its wiring has not been checked yet"
		default:
			blocked[b.Name] = "its wiring has not been written down yet"
		}
	}
	return ok, blocked
}
