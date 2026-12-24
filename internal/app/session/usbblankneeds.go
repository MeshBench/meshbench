package session

import (
	"fmt"
	"strings"

	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// blankNeeds is what a board has to have downloaded before it can be powered
// up blank: its emulator, and for an nRF52 the bootloader that is all a blank
// one holds. Asked first, so a window offers to fetch it; a start that found
// out for itself could only say that a flash image was missing.
func blankNeeds(b hw.Board) []need {
	out, waits := []need{}, []string{"the blank " + spaced(b.Name)}
	for _, tool := range missingTools(boardToolCount(b.Name)) {
		out = append(out, need{Kind: "emulator", Name: tool, Why: "the emulator " + spaced(b.Name) + " runs in",
			Verb: "resource.fetch", Nodes: waits, Params: map[string]any{"name": tool, "kind": "toolchain"}})
	}
	if b.Renode == nil {
		return out
	}
	boot := emulated.BootloaderFor(b.Name, "")
	if boot == "" {
		return append(out, need{Kind: "bootloader", Name: b.Name, Board: b.Name,
			Why:  "the board's own bootloader, which is all a blank one holds",
			Verb: "resource.fetch", Nodes: waits, Params: map[string]any{"name": b.Name, "kind": "bootloader"}})
	}
	if v := emulated.BootloaderSoftDeviceMissing(boot); v != "" {
		out = append(out, need{Kind: "softdevice", Name: "s140", Version: v,
			Why: "Nordic's radio stack, which the bootloader sits beside", Verb: "resource.fetch",
			Nodes: waits, Params: map[string]any{"name": "s140", "version": v, "kind": "softdevice"}})
	}
	return out
}

// blankMissing is the same said as a refusal, for a script that did not ask.
func blankMissing(b hw.Board) error {
	var names []string
	for _, n := range blankNeeds(b) {
		what := map[string]string{"emulator": "the " + n.Name + " emulator", "bootloader": "its bootloader",
			"softdevice": "Nordic's SoftDevice s140 v" + n.Version}[n.Kind]
		names = append(names, what)
	}
	if len(names) == 0 {
		return nil
	}
	return fmt.Errorf("a blank %s needs %s first: download it in System, Resources", spaced(b.Name), strings.Join(names, " and "))
}
