// The resource inventory in a shape the socket can carry.
//
// resource.list answered with how many rows there were and put the rows
// themselves in the snapshot, where only a panel can reach them. From outside
// the window "what does this machine hold, and what could it fetch" was
// therefore unanswerable - the same mistake nodes.stats, firmware.library, the
// study area and console.read each made, and it is fixed the same way.
package resources

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/resource"
	"github.com/MeshBench/meshbench/internal/app/state"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
)

func resourceRows(rows []state.ResourceRow) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"kind": r.Kind, "name": r.Name, "version": r.Version,
			"state": r.State, "bytes": r.Bytes, "estimated": r.Estimated,
			"path": r.Path,
			// Another release than version is what is here: a fetch replaces it.
			"outdated": r.Outdated, "installed": r.Installed,
			// Why carries the reason for anything that is not a plain on-disk
			// row, which for a tool this platform has no build for is the
			// whole content of the answer.
			"why":    r.Why,
			"boards": boardsUsing(r),
			// Where to get it when it cannot be got from here. A script
			// reading fetchable:false learns only that this is not the door.
			"howto": r.HowTo, "howto_panel": r.HowToPanel,
			// What a caller may do about it, so a script does not have to try
			// a fetch to find out that there is nothing to ask for.
			"fetchable": r.Fetchable, "licensed": r.Licensed, "auto": r.Auto,
			"removable": removable(r.State, r.Path, resourceCacheDir()),
		})
	}
	return out
}

// boardsUsing is the emulated boards that run on or start from a row: an
// emulator serves every board of its chips, a SoftDevice every nRF52, and a
// bootloader the one board it is for. Empty for a row no board needs, such as
// the map.
func boardsUsing(r state.ResourceRow) []string {
	out := []string{}
	boards, _ := hw.EmulatableBoards()
	for _, b := range boards {
		var uses bool
		switch resource.Kind(r.Kind) {
		case resource.ToolchainKind:
			uses = slices.Contains(resource.ToolsFor(b.MCU), r.Name)
		case resource.SoftDeviceKind:
			uses = strings.HasPrefix(b.MCU, "nRF52")
		case resource.BootloaderKind:
			uses = b.Name == r.Name
		}
		if uses {
			out = append(out, b.Name)
		}
	}
	return out
}

// removable is whether resource.remove can take a row away: only what
// MeshBench downloaded into its own cache. An emulator found beside the binary
// or named by a setting is somebody else's file - removing the cache's copy
// left the row on disk and the button looking broken, and deleting theirs is
// not this page's business.
func removable(st, path, cache string) bool {
	if st != string(resource.OnDisk) && st != string(resource.InUse) {
		return false
	}
	if path == "" || cache == "" {
		return false
	}
	rel, err := filepath.Rel(cache, path)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..")
}
