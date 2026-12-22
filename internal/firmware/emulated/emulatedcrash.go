package emulated

import "github.com/MeshBench/meshbench/internal/firmware"

// FixCoprocAtReset is the fix for a firmware that uses the floating point
// unit before anything has turned it on: the build's "coprocessors on at
// reset" setting.
const FixCoprocAtReset = "coproc_at_reset"

// coprocOff is that fault as ESP-IDF names it, and as Zephyr does.
var coprocOff = map[string]bool{"Coprocessor exception": true, "coprocessor disabled": true}

// Crash is what this board's console has said about crashing since it
// started, and the fix the workbench knows for it, if any.
//
// One fix is known. ESP-IDF's "Coprocessor exception" before any task exists
// is floating point used in a firmware's start-up, with the unit still off as
// the emulated chip leaves it at reset. A fork's published Heltec V3 build
// does exactly that, boots no further, and restarts every few seconds;
// started with the unit on it runs. Offered rather than applied, because the
// emulator turning it on is a choice the real register does not make for a
// firmware, and a firmware developer may be looking for exactly this fault.
func (e *EmulatedNode) Crash() (firmware.Crash, string) {
	if e.console == nil {
		return firmware.Crash{}, ""
	}
	c := e.console.Crash()
	fix := ""
	if coprocOff[c.Reason] && e.Machine != "" && !e.CoprocAtReset {
		fix = FixCoprocAtReset
	}
	return c, fix
}
